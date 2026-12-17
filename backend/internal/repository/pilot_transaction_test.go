//go:build integration

package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

// This test writes synthetic rows only to the disposable, migrated CI database.
func TestPilotDecisionTransaction(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	url := os.Getenv("VECTOR_TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("set VECTOR_TEST_DATABASE_URL to the disposable vector_test database")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal("invalid test database configuration")
	}
	c := cfg.ConnConfig
	if c.Host != "127.0.0.1" || c.Database != "vector_test" || c.User != "vector_app" || len(c.Fallbacks) != 0 {
		t.Fatal("expected the loopback CI database and application role")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	id := func(query string, args ...any) string {
		t.Helper()
		var value string
		if err := pool.QueryRow(ctx, query, args...).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	const addUser = "INSERT INTO users(email,role) VALUES(gen_random_uuid()::text || '@example.org',$1) RETURNING id"
	customer := id(addUser, "customer")
	executor := id(addUser, "executor")
	profile := id("INSERT INTO executor_profiles(user_id) VALUES ($1) RETURNING id", executor)
	company := id("INSERT INTO companies(owner_id,name) VALUES ($1,'Test') RETURNING id", customer)
	task := id(`INSERT INTO tasks(customer_id,company_id,title,status,assigned_executor_id)
        VALUES ($1,$2,'Test','PILOT_ACTIVE',$3) RETURNING id`, customer, company, profile)
	// Even a partially filled profile must not break matching for other executors.
	if _, err := NewMatchingRepository(pool).ListCandidates(ctx, task); err != nil {
		t.Fatalf("list candidates with optional fields unset: %v", err)
	}
	pilot := id(`INSERT INTO pilots(task_id,customer_id,executor_id,status,kpi_snapshot,results,agreed_amount,currency,submitted_at)
        VALUES ($1,$2,$3,'SUBMITTED','[{"name":"Time","unit":"min","target":3,"direction":"decrease"}]',
        '[{"name":"Time","actual_value":3}]',1000,'RUB',now()) RETURNING id`, task, customer, profile)
	repo := NewPilotRepository(pool, 3, 5)
	decision := model.PilotDecisionInput{Decision: "accept", DeadlineExceptionReason: "NONE"}
	decide := func(who string) error {
		updated, err := repo.Decide(ctx, who, pilot, decision, 12)
		if err == nil && (updated == nil || updated.ID != pilot || updated.Status != model.PilotStatusAccepted || updated.SimulatedEscrow.Status != model.SimulatedEscrowReleased) {
			t.Errorf("unexpected committed response: %+v", updated)
		}
		if err != nil && updated != nil {
			t.Errorf("rolled back transaction returned a pilot")
		}
		return err
	}

	check := func(expected string) {
		t.Helper()
		state := id(`SELECT concat_ws('/', t.status,p.status,coalesce(e.status,'missing'),
            (SELECT count(*) FROM trust_events WHERE pilot_id=p.id),
            (SELECT count(*) FROM pilot_events WHERE pilot_id=p.id AND event_type='RESULT_ACCEPTED'),
            (SELECT count(*) FROM activity_log WHERE subject_id=p.id AND event='pilot.ACCEPTED'))
            FROM tasks t JOIN pilots p ON p.task_id=t.id
            LEFT JOIN simulated_escrows e ON e.pilot_id=p.id WHERE p.id=$1`, pilot)
		if state != expected {
			t.Fatalf("expected %s, got %s", expected, state)
		}
	}
	if err := decide(executor); !errors.Is(err, ErrPilotForbidden) {
		t.Fatalf("non-owner: %v", err)
	}
	// A revision writes the status and event without touching escrow. Without
	// the escrow row the response cannot be read, so both writes must roll back.
	revise := model.PilotDecisionInput{Decision: "revise", Note: "Repeat the sample"}
	if got, err := repo.Decide(ctx, customer, pilot, revise, 12); !errors.Is(err, ErrPilotNotFound) || got != nil {
		t.Fatalf("unreadable result: %v, %v", got, err)
	}
	check("PILOT_ACTIVE/SUBMITTED/missing/0/0/0")
	if n := id(`SELECT count(*)::text FROM pilot_events WHERE pilot_id=$1 AND event_type='REVISION_REQUESTED'`, pilot); n != "0" {
		t.Fatalf("revision event survived rollback")
	}
	// The pilot UPDATE and its audit trigger precede settlement. Missing escrow must undo both.
	if err := decide(customer); !errors.Is(err, ErrPilotState) {
		t.Fatalf("missing escrow: %v", err)
	}
	check("PILOT_ACTIVE/SUBMITTED/missing/0/0/0")
	id("INSERT INTO simulated_escrows(pilot_id,amount,currency) VALUES($1,1000,'RUB') RETURNING id", pilot)

	stale := decision
	before := time.Unix(1, 0)
	stale.SubmittedAt = &before
	if got, err := repo.Decide(ctx, customer, pilot, stale, 12); !errors.Is(err, ErrPilotState) || got != nil {
		t.Fatalf("stale submission returned %v, %v", got, err)
	}
	check("PILOT_ACTIVE/SUBMITTED/HELD/0/0/0")
	start := make(chan struct{})
	outcomes := make(chan error, 2)
	for range 2 {
		go func() { <-start; outcomes <- decide(customer) }()
	}
	close(start)
	first, second := <-outcomes, <-outcomes
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, ErrPilotState) {
		t.Fatalf("want one commit and one conflict, got %v and %v", first, second)
	}
	check("COMPLETED/ACCEPTED/RELEASED/1/1/1")
	var correct bool
	if err := pool.QueryRow(ctx, "SELECT commission_amount=120 AND payout_amount=880 FROM simulated_escrows WHERE pilot_id=$1", pilot).Scan(&correct); err != nil || !correct {
		t.Fatalf("wrong simulated settlement: %v", err)
	}
}
