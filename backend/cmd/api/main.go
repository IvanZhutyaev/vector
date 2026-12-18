package main

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/config"
	"github.com/IvanZhutyaev/vector/backend/internal/db"
	"github.com/IvanZhutyaev/vector/backend/internal/handler"
	"github.com/IvanZhutyaev/vector/backend/internal/knowledge"
	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/migrate"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
	"github.com/IvanZhutyaev/vector/backend/internal/telemetry"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.Load()
	logger := telemetry.Logger(os.Stdout)
	slog.SetDefault(logger)
	if err := cfg.Validate(); err != nil {
		logger.Error("invalid configuration", "reason", err.Error())
		os.Exit(1)
	}

	// Postgres может подниматься дольше backend (особенно после рестарта
	// codespace/VPS, когда контейнеры стартуют одновременно). Ждём до ~90 сек,
	// иначе репозитории получают nil-пул и каждый запрос падает с panic.
	var database *db.Pool
	if cfg.DatabaseURL != "" {
		for attempt := 1; attempt <= 45; attempt++ {
			database, _ = db.New(cfg.DatabaseURL)
			if database != nil {
				break
			}
			slog.Warn("database not ready, retrying", "attempt", attempt)
			time.Sleep(2 * time.Second)
		}
	}

	if cfg.DatabaseURL != "" && database == nil {
		logger.Error("database unavailable")
		os.Exit(1)
	}
	if database != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var err error
		if cfg.Production {
			err = migrate.Check(ctx, database.Pool)
		} else {
			err = migrate.ApplyMigrations(ctx, database.Pool, false, "")
		}
		if err != nil {
			logger.Error("database schema unavailable", "err", err)
			os.Exit(1)
		}
		defer database.Close()
	}
	var databasePool *pgxpool.Pool
	if database != nil {
		databasePool = database.Pool
	}

	client := aiclient.New(cfg.AIBaseURL)

	// Репозитории
	userRepo := repository.NewUserRepository(databasePool)
	companyRepo := repository.NewCompanyRepository(databasePool)
	executorRepo := repository.NewExecutorRepository(databasePool)
	executorEvidenceRepo := repository.NewExecutorEvidenceRepository(databasePool)
	matchingRepo := repository.NewMatchingRepository(databasePool)
	pilotRepo := repository.NewPilotRepository(databasePool, cfg.PilotMaxActivePerExecutor, cfg.PilotMaxActivePerCustomer)
	trustRepo := repository.NewTrustRepository(databasePool)
	adminRepo := repository.NewAdminRepository(databasePool)
	reviewRepo := repository.NewReviewRepository(databasePool)
	aiUsageRepo := repository.NewAIUsageRepository(databasePool)
	notificationRepo := repository.NewNotificationRepository(databasePool)
	diagnosticRepo := repository.NewDiagnosticRepository(databasePool)
	taskRepo := repository.NewTaskRepository(databasePool)

	// Сервисы
	jwtSecret := cfg.JWTSecret
	factorKey := cfg.MFASecret
	if jwtSecret == "" || strings.Contains(jwtSecret, "change-me") {
		jwtSecret = rand.Text() + rand.Text()
		slog.Warn("temporary JWT key, set JWT_SECRET to persist sessions")
	} else if factorKey == "" {
		factorKey = jwtSecret
	}
	notificationService := service.NewNotificationService(notificationRepo, userRepo)
	authService := service.NewAuthService(userRepo, notificationService, jwtSecret, factorKey, 15*time.Minute, 7*24*time.Hour)
	companyService := service.NewCompanyService(companyRepo)
	trustScoring := service.TrustScoring{
		CriterionWeights:   cfg.Scoring.TrustCriterionWeights,
		MinKPIPilots:       cfg.Scoring.TrustMinKPIPilots,
		MinDeadlinePilots:  cfg.Scoring.TrustMinDeadlinePilots,
		MinRepeatCustomers: cfg.Scoring.TrustMinRepeatCustomers,
		MinInvitations:     cfg.Scoring.TrustMinInvitations,
		FinalPilotCount:    cfg.Scoring.TrustFinalPilotCount,
	}
	trustService := service.NewTrustService(userRepo, executorRepo, trustRepo, trustScoring)
	executorService := service.NewExecutorService(executorRepo, executorEvidenceRepo, trustService)
	executorEvidenceService := service.NewExecutorEvidenceService(executorEvidenceRepo, executorRepo, userRepo)
	aiPricing := service.AIUsagePricing{
		InputPerMillionRub:  cfg.AIInputTokenPriceRub,
		OutputPerMillionRub: cfg.AIOutputTokenPriceRub,
	}
	diagnosticService := service.NewDiagnosticService(diagnosticRepo, companyRepo, client, aiUsageRepo, aiPricing, notificationService)
	taskService := service.NewTaskService(taskRepo, companyRepo, userRepo)
	matchScoring := service.MatchScoring{
		TaskFitWeight:      cfg.Scoring.MatchTaskFitWeight,
		ReliabilityWeight:  cfg.Scoring.MatchReliabilityWeight,
		NeutralReliability: cfg.Scoring.MatchNeutralReliability,
		RepeatCollabBonus:  cfg.Scoring.MatchRepeatCollabBonus,

		FitSkillsWeight:          cfg.Scoring.FitSkillsWeight,
		FitStackWeight:           cfg.Scoring.FitStackWeight,
		FitIndustryWeight:        cfg.Scoring.FitIndustryWeight,
		FitSimilarProjectsWeight: cfg.Scoring.FitSimilarWeight,
		FitBudgetTimelineWeight:  cfg.Scoring.FitBudgetTimelineWeight,
		TrustHistoryWeight:       cfg.Scoring.TrustHistoryWeight,
	}
	matchingService := service.NewMatchingService(taskRepo, matchingRepo, executorEvidenceRepo, userRepo, executorRepo, trustService, notificationService, client, aiUsageRepo, matchScoring, aiPricing)
	pilotService := service.NewPilotService(pilotRepo, taskRepo, userRepo, executorRepo, notificationService, cfg.PlatformCommissionPct)
	adminService := service.NewAdminService(userRepo, adminRepo, aiUsageRepo, notificationService)
	reviewService := service.NewReviewService(reviewRepo, executorRepo, notificationService)

	// Хендлеры
	authHandler := handler.NewAuthHandler(authService)
	companyHandler := handler.NewCompanyHandler(companyService)
	executorHandler := handler.NewExecutorHandler(executorService)
	executorEvidenceHandler := handler.NewExecutorEvidenceHandler(executorEvidenceService)
	diagnosticHandler := handler.NewDiagnosticHandler(diagnosticService)
	taskHandler := handler.NewTaskHandler(taskService)
	matchingHandler := handler.NewMatchingHandler(matchingService)
	pilotHandler := handler.NewPilotHandler(pilotService)
	trustHandler := handler.NewTrustHandler(trustService)
	adminHandler := handler.NewAdminHandler(adminService, client)
	usersHandler := handler.NewUsersHandler(userRepo)
	reviewHandler := handler.NewReviewHandler(reviewService)
	notificationHandler := handler.NewNotificationHandler(notificationService)

	// Middleware
	jwtAuth := middleware.Auth([]byte(jwtSecret), userRepo.ActiveSession)
	authMiddleware := func(h http.Handler) http.Handler {
		return jwtAuth(middleware.ValidateUUIDParams(h))
	}
	proxy := middleware.NewProxy(cfg.TrustedProxyHost)
	authLimiter := proxy.RateLimit(cfg.AuthRateLimitPerMinute, time.Minute)
	aiLimiter := proxy.RateLimit(cfg.AIRateLimitPerMinute, time.Minute)

	health := handler.NewHealth(client, database)

	mux := http.NewServeMux()

	// Публичные health (без изменений)
	mux.Handle("GET /api/v1/demo/scenarios", proxy.RateLimit(60, time.Minute)(handler.DemoScenarios(client)))
	mux.HandleFunc("GET /health", health.Backend)
	mux.HandleFunc("GET /readyz", health.Available)
	mux.HandleFunc("GET /health/dependencies", health.Dependencies)
	mux.HandleFunc("GET /health/ready", health.Ready)

	// Публичные auth
	mux.Handle("POST /api/v1/auth/register", authLimiter(http.HandlerFunc(authHandler.Register)))
	mux.Handle("POST /api/v1/auth/login", authLimiter(http.HandlerFunc(authHandler.Login)))
	mux.Handle("POST /api/v1/auth/refresh", authLimiter(http.HandlerFunc(authHandler.Refresh)))
	mux.Handle("POST /api/v1/auth/logout", authLimiter(http.HandlerFunc(authHandler.Logout)))

	team := handler.Team(databasePool)
	mux.Handle("GET /api/v1/team", authMiddleware(team))
	mux.Handle("POST /api/v1/team", authMiddleware(authLimiter(team)))
	mux.Handle("GET /api/v1/team/{company}", authMiddleware(team))
	mux.Handle("POST /api/v1/auth/factor", authMiddleware(authLimiter(http.HandlerFunc(authHandler.Factor))))

	// Защищённые auth
	mux.Handle("GET /api/v1/auth/me", authMiddleware(http.HandlerFunc(authHandler.Me)))
	mux.Handle("GET /api/v1/users/me", authMiddleware(http.HandlerFunc(usersHandler.GetMe)))
	mux.Handle("PATCH /api/v1/users/me", authMiddleware(http.HandlerFunc(usersHandler.UpdateMe)))

	// Компании
	mux.Handle("POST /api/v1/companies", authMiddleware(http.HandlerFunc(companyHandler.Create)))
	mux.HandleFunc("GET /api/v1/companies", companyHandler.List)
	mux.Handle("GET /api/v1/companies/{id}", middleware.ValidateUUIDParams(http.HandlerFunc(companyHandler.GetByID)))
	mux.Handle("GET /api/v1/companies/me", authMiddleware(http.HandlerFunc(companyHandler.GetMy)))
	mux.Handle("PATCH /api/v1/companies/{id}", authMiddleware(http.HandlerFunc(companyHandler.Update)))

	// Исполнители
	mux.Handle("POST /api/v1/executors/profile", authMiddleware(http.HandlerFunc(executorHandler.Create)))
	mux.HandleFunc("GET /api/v1/executors", executorHandler.List)
	mux.Handle("GET /api/v1/executors/{id}", middleware.ValidateUUIDParams(http.HandlerFunc(executorHandler.GetByID)))
	mux.Handle("GET /api/v1/executors/{id}/verification", middleware.ValidateUUIDParams(http.HandlerFunc(executorHandler.Verification)))
	mux.Handle("POST /api/v1/executors/me/verification", authMiddleware(http.HandlerFunc(executorHandler.SubmitVerification)))
	mux.Handle("GET /api/v1/executors/{id}/trust-score", authMiddleware(http.HandlerFunc(trustHandler.Score)))
	mux.Handle("GET /api/v1/executors/{id}/trust-score/details", authMiddleware(http.HandlerFunc(trustHandler.Details)))
	mux.Handle("GET /api/v1/executors/{id}/trust-score/history", authMiddleware(http.HandlerFunc(trustHandler.History)))
	mux.Handle("GET /api/v1/executors/me", authMiddleware(http.HandlerFunc(executorHandler.GetMe)))
	mux.Handle("PATCH /api/v1/executors/profile/{id}", authMiddleware(http.HandlerFunc(executorHandler.Update)))
	mux.HandleFunc("GET /api/v1/skills", executorEvidenceHandler.ListSkills)
	mux.Handle("GET /api/v1/executors/me/skills", authMiddleware(http.HandlerFunc(executorEvidenceHandler.ListMySkills)))
	mux.Handle("PUT /api/v1/executors/me/skills", authMiddleware(http.HandlerFunc(executorEvidenceHandler.ReplaceMySkills)))
	mux.Handle("GET /api/v1/executors/me/projects", authMiddleware(http.HandlerFunc(executorEvidenceHandler.ListMyProjects)))
	mux.Handle("POST /api/v1/executors/me/projects", authMiddleware(http.HandlerFunc(executorEvidenceHandler.CreateProject)))
	mux.Handle("GET /api/v1/executors/me/matches", authMiddleware(http.HandlerFunc(matchingHandler.ListMyInvitations)))
	mux.Handle("POST /api/v1/executors/me/matches/{matchId}/respond", authMiddleware(http.HandlerFunc(matchingHandler.RespondToInvitation)))
	mux.Handle("PUT /api/v1/matches/{matchId}/offer", authMiddleware(http.HandlerFunc(matchingHandler.SaveOffer)))
	mux.Handle("POST /api/v1/pilots/{pilotId}/milestones", authMiddleware(http.HandlerFunc(pilotHandler.ReportMilestone)))
	mux.Handle("POST /api/v1/matches/{matchId}/explain", authMiddleware(aiLimiter(http.HandlerFunc(matchingHandler.ExplainMatch))))
	mux.Handle("GET /api/v1/matches/{matchId}/messages", authMiddleware(http.HandlerFunc(matchingHandler.ListMatchMessages)))
	mux.Handle("POST /api/v1/matches/{matchId}/messages", authMiddleware(http.HandlerFunc(matchingHandler.SendMatchMessage)))
	mux.Handle("GET /api/v1/executors/me/trust", authMiddleware(http.HandlerFunc(trustHandler.GetMySummary)))
	mux.Handle("GET /api/v1/customers/me/reliability", authMiddleware(http.HandlerFunc(trustHandler.CustomerReliability)))
	mux.Handle("GET /api/v1/customers/{userId}/reliability", authMiddleware(http.HandlerFunc(trustHandler.CustomerReliability)))

	// AI-диагностика
	mux.Handle("GET /api/v1/management", authMiddleware(handler.Management(databasePool)))
	library := &knowledge.Handler{DB: databasePool, Companies: companyRepo, AI: client}
	for _, method := range []string{"GET", "POST"} {
		mux.Handle(method+" /api/v1/management/finance", authMiddleware(http.HandlerFunc(library.Finance)))
	}
	for _, method := range []string{"GET", "PUT"} {
		mux.Handle(method+" /api/v1/management/finance/{id}", authMiddleware(http.HandlerFunc(library.FinancePlan)))
	}
	mux.Handle("POST /api/v1/copilot", authMiddleware(aiLimiter(http.HandlerFunc(library.Copilot))))
	for _, method := range []string{"GET", "POST", "DELETE"} {
		mux.Handle(method+" /api/v1/copilot/memory", authMiddleware(http.HandlerFunc(library.Memory)))
	}
	mux.Handle("GET /api/v1/knowledge", authMiddleware(http.HandlerFunc(library.List)))
	mux.Handle("POST /api/v1/knowledge", authMiddleware(aiLimiter(http.HandlerFunc(library.Add))))
	mux.Handle("POST /api/v1/knowledge/{id}/replace", authMiddleware(aiLimiter(http.HandlerFunc(library.Add))))
	mux.Handle("POST /api/v1/knowledge/query", authMiddleware(aiLimiter(http.HandlerFunc(library.Query))))
	mux.Handle("POST /api/v1/knowledge/{id}/discover", authMiddleware(aiLimiter(http.HandlerFunc(library.Discover))))
	mux.Handle("GET /api/v1/knowledge/{id}/processes", authMiddleware(http.HandlerFunc(library.Processes)))
	mux.Handle("POST /api/v1/knowledge/{id}/processes", authMiddleware(http.HandlerFunc(library.SaveProcesses)))
	mux.Handle("POST /api/v1/knowledge/{id}/audit", authMiddleware(aiLimiter(http.HandlerFunc(library.Audit))))
	mux.Handle("DELETE /api/v1/knowledge/{id}", authMiddleware(http.HandlerFunc(library.Delete)))

	mux.Handle("POST /api/v1/diagnostics", authMiddleware(aiLimiter(http.HandlerFunc(diagnosticHandler.Start))))
	mux.Handle("GET /api/v1/diagnostics", authMiddleware(http.HandlerFunc(diagnosticHandler.List)))
	mux.Handle("GET /api/v1/diagnostics/{id}", authMiddleware(http.HandlerFunc(diagnosticHandler.Get)))
	mux.Handle("POST /api/v1/diagnostics/{id}/messages", authMiddleware(aiLimiter(http.HandlerFunc(diagnosticHandler.AddMessage))))
	mux.Handle("POST /api/v1/diagnostics/{id}/complete", authMiddleware(aiLimiter(http.HandlerFunc(diagnosticHandler.Complete))))
	mux.Handle("GET /api/v1/diagnostics/{id}/result", authMiddleware(http.HandlerFunc(diagnosticHandler.GetResult)))
	mux.Handle("PATCH /api/v1/diagnostics/{id}/task-draft", authMiddleware(http.HandlerFunc(diagnosticHandler.UpdateTaskDraft)))
	mux.Handle("POST /api/v1/diagnostics/{id}/cancel", authMiddleware(http.HandlerFunc(diagnosticHandler.Cancel)))

	// Tasks
	mux.Handle("POST /api/v1/tasks", authMiddleware(http.HandlerFunc(taskHandler.Create)))
	mux.Handle("GET /api/v1/tasks", authMiddleware(http.HandlerFunc(taskHandler.List)))
	mux.Handle("GET /api/v1/tasks/{id}", authMiddleware(http.HandlerFunc(taskHandler.Get)))
	mux.Handle("PATCH /api/v1/tasks/{id}", authMiddleware(http.HandlerFunc(taskHandler.UpdateDraft)))
	mux.Handle("POST /api/v1/tasks/{id}/publish", authMiddleware(http.HandlerFunc(taskHandler.Publish)))
	mux.Handle("POST /api/v1/tasks/{id}/launch", authMiddleware(http.HandlerFunc(taskHandler.Launch)))
	mux.Handle("POST /api/v1/tasks/{id}/cancel", authMiddleware(http.HandlerFunc(taskHandler.Cancel)))
	mux.Handle("POST /api/v1/tasks/{id}/match", authMiddleware(http.HandlerFunc(matchingHandler.MatchTask)))
	mux.Handle("GET /api/v1/tasks/{id}/matches", authMiddleware(http.HandlerFunc(matchingHandler.ListTaskMatches)))
	mux.Handle("POST /api/v1/tasks/{id}/apply", authMiddleware(http.HandlerFunc(matchingHandler.ApplyToTask)))
	mux.Handle("POST /api/v1/tasks/{id}/assign", authMiddleware(http.HandlerFunc(matchingHandler.AssignExecutor)))
	mux.Handle("GET /api/v1/mentors/me/pilots", authMiddleware(http.HandlerFunc(pilotHandler.MentorList)))
	mux.Handle("POST /api/v1/tasks/{id}/pilot", authMiddleware(http.HandlerFunc(pilotHandler.Start)))
	mux.Handle("GET /api/v1/tasks/{id}/pilot", authMiddleware(http.HandlerFunc(pilotHandler.GetByTask)))
	mux.Handle("POST /api/v1/pilots/{pilotId}/submit", authMiddleware(http.HandlerFunc(pilotHandler.Submit)))
	mux.Handle("POST /api/v1/pilots/{pilotId}/decision", authMiddleware(http.HandlerFunc(pilotHandler.Decide)))
	mux.Handle("GET /api/v1/pilots/{pilotId}/events", authMiddleware(http.HandlerFunc(pilotHandler.Events)))
	mux.Handle("GET /api/v1/pilots/{pilotId}/nda", authMiddleware(http.HandlerFunc(pilotHandler.GetNDA)))
	mux.Handle("POST /api/v1/pilots/{pilotId}/nda/accept", authMiddleware(http.HandlerFunc(pilotHandler.AcceptNDA)))
	mux.Handle("POST /api/v1/pilots/{pilotId}/review", authMiddleware(http.HandlerFunc(reviewHandler.Create)))
	mux.Handle("GET /api/v1/executors/{id}/reviews", authMiddleware(http.HandlerFunc(reviewHandler.ListForExecutor)))
	mux.Handle("GET /api/v1/reviews/mine", authMiddleware(http.HandlerFunc(reviewHandler.ListMine)))

	// Администрирование
	mux.Handle("GET /api/v1/admin/models", authMiddleware(http.HandlerFunc(adminHandler.Models)))
	mux.Handle("POST /api/v1/admin/models", authMiddleware(http.HandlerFunc(adminHandler.Models)))
	mux.Handle("GET /api/v1/admin/stats", authMiddleware(http.HandlerFunc(adminHandler.Stats)))
	mux.Handle("GET /api/v1/admin/ai-usage", authMiddleware(http.HandlerFunc(adminHandler.AIUsage)))
	mux.Handle("GET /api/v1/notifications", authMiddleware(http.HandlerFunc(notificationHandler.List)))
	mux.Handle("POST /api/v1/notifications/{id}/read", authMiddleware(http.HandlerFunc(notificationHandler.MarkRead)))
	mux.Handle("POST /api/v1/notifications/read-all", authMiddleware(http.HandlerFunc(notificationHandler.MarkAllRead)))
	mux.Handle("GET /api/v1/admin/users", authMiddleware(http.HandlerFunc(adminHandler.ListUsers)))
	mux.Handle("GET /api/v1/admin/tasks", authMiddleware(http.HandlerFunc(adminHandler.ListTasks)))
	mux.Handle("GET /api/v1/admin/pilots", authMiddleware(http.HandlerFunc(adminHandler.ListPilots)))
	mux.Handle("GET /api/v1/admin/verifications", authMiddleware(http.HandlerFunc(adminHandler.ListVerifications)))
	mux.Handle("POST /api/v1/admin/companies/{id}/verification", authMiddleware(http.HandlerFunc(adminHandler.ModerateCompany)))
	mux.Handle("POST /api/v1/admin/users/{id}/moderate", authMiddleware(http.HandlerFunc(adminHandler.Moderate)))

	if databasePool != nil {
		jobs, stopJobs := context.WithCancel(context.Background())
		finished := make(chan struct{})
		go func() { defer close(finished); repository.Maintain(jobs, databasePool) }()
		defer func() { stopJobs(); <-finished }()
	}
	observer := telemetry.New(logger)
	if cfg.MetricsAddr != "" {
		observer.Probe("postgres", database.Healthy)
		observer.Probe("ai", func(ctx context.Context) bool { _, err := client.Health(ctx); return err == nil })
		if databasePool != nil {
			observer.Pool(databasePool)
		}
		listener, err := net.Listen("tcp", cfg.MetricsAddr)
		if err != nil {
			logger.Error("metrics listener unavailable", "err", err)
			os.Exit(1)
		}
		metrics := &http.Server{Handler: observer.Handler(), ReadHeaderTimeout: 3 * time.Second, WriteTimeout: 7 * time.Second, IdleTimeout: 30 * time.Second}
		defer metrics.Close()
		go func() {
			if err := metrics.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
				logger.Error("metrics server stopped", "err", err)
			}
		}()
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           observer.Wrap(withCORS(cfg.CORSOrigin, mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      240 * time.Second,
		IdleTimeout:       75 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}

	logger.Info("backend listening",
		"port", cfg.Port,
		"database_configured", cfg.DatabaseURL != "",
		"database_connected", database != nil,
	)

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("shutdown", "err", err)
		os.Exit(1)
	}
}

func withCORS(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID, Retry-After")
		w.Header().Set("Access-Control-Max-Age", "600")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
