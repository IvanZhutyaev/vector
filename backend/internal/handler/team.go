package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/response"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Do not expose other users' account events to company owners.
const accountOverview = `
WITH owned AS (SELECT id,name FROM companies WHERE owner_id=$1),
events AS (
 SELECT id,occurred_at,event,subject_id,company_id FROM activity_log
 WHERE account_id=$1 OR company_id IN (SELECT id FROM owned)
 ORDER BY id DESC LIMIT 100
)
SELECT json_build_object(
 'id',$1::uuid,
 'enabled',EXISTS(SELECT FROM account_factors WHERE user_id=$1 AND pending_session IS NULL),
 'owned',coalesce((SELECT json_agg(o ORDER BY name,id) FROM owned o),'[]'),
 'members',coalesce((SELECT json_agg(json_build_object('company',m.company_id,
   'id',u.id,'email',u.email,'permission',m.permission) ORDER BY u.email)
   FROM company_members m JOIN users u ON u.id=m.user_id JOIN owned o ON o.id=m.company_id),'[]'),
 'shared',coalesce((SELECT json_agg(json_build_object('id',c.id,'name',c.name,'permission',m.permission) ORDER BY c.name,c.id)
   FROM companies c JOIN company_members m ON c.id=m.company_id JOIN users u ON u.id=c.owner_id
   WHERE m.user_id=$1 AND u.status='active'),'[]'),
 'events',coalesce((SELECT json_agg(e ORDER BY e.id DESC) FROM events e),'[]'))`

// A single statement verifies membership, scopes the read and records it.
const sharedOverview = `
WITH permitted AS (
 SELECT c.id,c.name,c.owner_id,m.permission FROM companies c JOIN company_members m ON m.company_id=c.id
 JOIN users u ON u.id=c.owner_id AND u.status='active'
 WHERE m.user_id=$1 AND c.id::text=$2 FOR SHARE OF m
), logged AS (
 INSERT INTO activity_log(company_id,event,subject_id)
 SELECT id,'team.view.'||permission,$1 FROM permitted RETURNING company_id
)
SELECT json_build_object('name',p.name,'permission',p.permission,
 'tasks',coalesce((SELECT json_agg(json_build_object('title',t.title,'status',t.status,'deadline',t.deadline,
    'pilot',pilots.status) ORDER BY t.deadline NULLS LAST,t.created_at DESC)
    FROM tasks t LEFT JOIN pilots ON pilots.task_id=t.id WHERE t.company_id=p.id
    AND t.customer_id=p.owner_id AND t.status NOT IN ('DRAFT','CANCELLED')),'[]'),
 'plans',coalesce((SELECT json_agg(json_build_object('id',f.id,'baseline',f.baseline,
    'actuals',f.actuals,'revision',f.revision) ORDER BY f.created_at DESC)
    FROM financial_plans f WHERE p.permission='finance' AND f.company_id=p.id AND f.owner_id=p.owner_id),'[]'))
FROM permitted p JOIN logged l ON l.company_id=p.id`

func Team(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		if db == nil {
			response.Error(w, 503, "UNAVAILABLE", "База недоступна.", nil)
			return
		}
		ctx := r.Context()
		uid := ctx.Value(middleware.UserIDKey).(string)
		var payload json.RawMessage
		var err error
		switch {
		case r.Method == http.MethodPost:
			var req struct{ Company, Member, Email, Permission string }
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req) != nil ||
				(req.Permission != "projects" && req.Permission != "finance" && req.Permission != "revoke") {
				response.Error(w, 400, "INVALID_REQUEST", "Проверьте параметры доступа.", nil)
				return
			}
			err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
				var company, member string
				err := tx.QueryRow(ctx, `SELECT c.id,u.id FROM companies c CROSS JOIN users u
      WHERE c.id::text=$1 AND c.owner_id=$2 AND u.id::text=$3 AND u.id<>c.owner_id
      AND ($4='revoke' OR (u.email=$5 AND u.status='active')) FOR UPDATE OF c`,
					req.Company, uid, strings.TrimSpace(req.Member), req.Permission, strings.TrimSpace(req.Email)).Scan(&company, &member)
				if err != nil {
					return err
				}
				if req.Permission == "revoke" {
					_, err = tx.Exec(ctx, "DELETE FROM company_members WHERE company_id=$1 AND user_id=$2", company, member)
				} else {
					_, err = tx.Exec(ctx, `INSERT INTO company_members(company_id,user_id,permission) VALUES($1,$2,$3)
       ON CONFLICT(company_id,user_id) DO UPDATE SET permission=excluded.permission`, company, member, req.Permission)
				}
				if err != nil {
					return err
				}
				_, err = tx.Exec(ctx, `INSERT INTO activity_log(account_id,company_id,event,subject_id) VALUES($1,$2,$3,$4)`, uid, company, "team."+req.Permission, member)
				return err
			})
			payload = json.RawMessage("true")
		case r.PathValue("company") != "":
			err = db.QueryRow(ctx, sharedOverview, uid, r.PathValue("company")).Scan(&payload)
		default:
			err = db.QueryRow(ctx, accountOverview, uid).Scan(&payload)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, 403, "NO_ACCESS", "Проверьте права, почту и код сотрудника.", nil)
			return
		}
		if err != nil {
			response.Error(w, 503, "UNAVAILABLE", "Не удалось загрузить данные команды.", nil)
			return
		}
		response.OK(w, payload)
	}
}
