//go:build integration

package repository

import (
	"encoding/json"
	"testing"

	"github.com/IvanZhutyaev/vector/backend/internal/testdb"
)

func TestLatestDiagnostics(t *testing.T) {
	db := testdb.Open(t)
	ctx := t.Context()
	owner, company := testdb.Company(t, db)
	other, otherCompany := testdb.Company(t, db)
	_, err := db.Exec(ctx, `
        INSERT INTO diagnostics(user_id,company_id,status,result_data,created_at,completed_at,task_draft)
        SELECT $1,$2,status,jsonb_build_object('process_facts',jsonb_build_object('label',label)),
          now()-age*interval '1 day',now()-completed*interval '1 day', jsonb_build_object('title',title)
        FROM (VALUES
          ('COMPLETED','А',5,4,'old'),('COMPLETED','А',8,2,'winner'),
          ('IN_PROGRESS','А',1,0,'draft'),('COMPLETED','Б',3,NULL,'fallback'),
          ('COMPLETED',NULL,0,0,'missing'),('COMPLETED','В',0,0,'tie1'),('COMPLETED','В',0,0,'tie2')
        ) AS sample(status,label,age,completed,title)`, owner, company)
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{owner, otherCompany}, {other, company}} {
		_, err = db.Exec(ctx, `INSERT INTO diagnostics(user_id,company_id,status,result_data)
        VALUES ($1,$2,'COMPLETED','{"process_facts":{"label":"foreign"}}')`, pair[0], pair[1])
		if err != nil {
			t.Fatal(err)
		}
	}
	raw, err := ManagementSnapshot(ctx, db, owner, company)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Opportunities []struct{ ID, Title string }
		History       []json.RawMessage
	}
	if err = json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	tie := testdb.ID(t, db, `SELECT id FROM diagnostics WHERE user_id=$1 AND company_id=$2 AND task_draft->>'title' LIKE 'tie%' ORDER BY id LIMIT 1`, owner, company)
	if len(report.History) != 12 || len(report.Opportunities) != 3 || report.Opportunities[0].ID != tie || report.Opportunities[1].Title != "winner" || report.Opportunities[2].Title != "fallback" {
		t.Fatalf("unexpected report: %+v", report.Opportunities)
	}
}
