package router

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/middleware"
	"github.com/busato/hub/backend/internal/modules/access"
	authmodule "github.com/busato/hub/backend/internal/modules/auth"
	"github.com/busato/hub/backend/internal/modules/card"
	"github.com/busato/hub/backend/internal/modules/dashboard"
	"github.com/busato/hub/backend/internal/modules/dashboards"
	"github.com/busato/hub/backend/internal/modules/datasource"
	"github.com/busato/hub/backend/internal/modules/dataview"
	"github.com/busato/hub/backend/internal/modules/dfecertificate"
	"github.com/busato/hub/backend/internal/modules/dfeconsulta"
	"github.com/busato/hub/backend/internal/modules/dfeempresa"
	"github.com/busato/hub/backend/internal/modules/estoqueconsulta"
	"github.com/busato/hub/backend/internal/modules/fpagrec"
	"github.com/busato/hub/backend/internal/modules/health"
	"github.com/busato/hub/backend/internal/modules/pcadreq"
	"github.com/busato/hub/backend/internal/modules/pireqpar"
	"github.com/busato/hub/backend/internal/modules/pireqparadiant"
	"github.com/busato/hub/backend/internal/modules/pitenreq"
	"github.com/busato/hub/backend/internal/modules/preferences"
	"github.com/busato/hub/backend/internal/modules/scripts"
	"github.com/busato/hub/backend/internal/modules/silangit"
	"github.com/busato/hub/backend/internal/modules/spessoas"
	"github.com/busato/hub/backend/internal/modules/sproduto"
	"github.com/busato/hub/backend/internal/modules/sqlquery"
	"github.com/busato/hub/backend/internal/modules/stagingpireqpar"
	"github.com/busato/hub/backend/internal/modules/susr"
	"github.com/busato/hub/backend/internal/secrets"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func Setup(
	cfg *config.Config,
	db *sqlx.DB,
	controlDB *sqlx.DB,
	userPool *database.UserPool,
	datasourceRepo *datasource.Repository,
	cipher *secrets.Cipher,
) *gin.Engine {
	gin.SetMode(cfg.GinMode)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:8080"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	api := r.Group("/api/v1")

	healthHandler := health.NewHandler(health.NewService(health.NewRepository(db, cfg.Database.Driver)))
	healthHandler.RegisterRoutes(api)

	authService := authmodule.NewService(authmodule.NewRepository(db), userPool, cfg.Database, cfg.JWTSecret, cfg.JWTTTL)
	authHandler := authmodule.NewHandler(authService)
	authHandler.RegisterPublicRoutes(api)

	protected := api.Group("")
	protected.Use(middleware.JWT(authService))
	protected.Use(middleware.UserDB(userPool))

	authHandler.RegisterProtectedRoutes(protected)

	dashboardHandler := dashboard.NewHandler(dashboard.NewService())
	dashboardHandler.RegisterRoutes(protected)

	pcadreqRepo := pcadreq.NewRepository()
	pitenreqRepo := pitenreq.NewRepository()
	pireqparRepo := pireqpar.NewRepository()
	pcadreq.NewHandler(pcadreq.NewService(pcadreqRepo, pitenreqRepo, pireqparRepo)).RegisterRoutes(protected)
	pitenreq.NewHandler(pitenreq.NewService(pitenreqRepo)).RegisterRoutes(protected)
	pireqpar.NewHandler(pireqpar.NewService(pireqparRepo)).RegisterRoutes(protected)
	spessoas.NewHandler(spessoas.NewService(spessoas.NewRepository())).RegisterRoutes(protected)
	fpagrec.NewHandler(fpagrec.NewService(fpagrec.NewRepository())).RegisterRoutes(protected)
	sproduto.NewHandler(sproduto.NewService(sproduto.NewRepository())).RegisterRoutes(protected)
	silangit.NewHandler(silangit.NewService(silangit.NewRepository())).RegisterRoutes(protected)
	preferences.NewHandler(preferences.NewService(preferences.NewRepository(controlDB))).RegisterRoutes(protected)
	access.NewHandler(access.NewService(access.NewRepository(controlDB))).RegisterRoutes(protected)
	dfecertificate.NewHandler(dfecertificate.NewService(dfecertificate.NewRepository(controlDB), cipher)).RegisterRoutes(protected)
	datasourceService := datasource.NewService(datasourceRepo)
	dfeempresa.NewHandler(dfeempresa.NewService(dfeempresa.NewRepository(controlDB)).ComFontes(datasourceService)).RegisterRoutes(protected)
	dfeconsulta.NewHandler(dfeconsulta.NewService(dfeempresa.NewRepository(controlDB), datasourceService)).RegisterRoutes(protected)
	estoqueconsulta.NewHandler(estoqueconsulta.NewService(db, cfg.Database, cfg.Estoque)).RegisterRoutes(protected)
	scriptsService := scripts.NewService(scripts.NewRepository(controlDB))
	scripts.NewHandler(scriptsService).RegisterRoutes(protected)
	datasource.NewHandler(datasourceService).RegisterRoutes(protected)
	sqlqueryService := sqlquery.NewService(datasourceService)
	sqlquery.NewHandler(sqlqueryService).RegisterRoutes(protected)
	dataview.NewHandler(dataview.NewService(
		dataview.NewRepository(controlDB),
		scriptsService,
		sqlqueryService,
	)).RegisterRoutes(protected)
	card.NewHandler(card.NewService(card.NewRepository(controlDB))).RegisterRoutes(protected)
	dashboards.NewHandler(dashboards.NewService(dashboards.NewRepository(controlDB))).RegisterRoutes(protected)
	susr.NewHandler(susr.NewService(susr.NewRepository(db))).RegisterRoutes(protected)
	stagingpireqpar.NewHandler(stagingpireqpar.NewService(stagingpireqpar.NewRepository())).RegisterRoutes(protected)
	pireqparadiant.NewHandler(pireqparadiant.NewService(pireqparadiant.NewRepository())).RegisterRoutes(protected)

	registerFrontend(r)

	return r
}

func registerFrontend(r *gin.Engine) {
	distPath := resolveFrontendDist()
	if distPath == "" {
		r.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message":  "Busato Hub API",
				"frontend": "Execute: cd frontend && npm run dev — depois acesse http://localhost:5173",
				"health":   "/api/v1/health",
			})
		})
		return
	}

	assetsPath := filepath.Join(distPath, "assets")
	r.Static("/assets", assetsPath)

	if _, err := os.Stat(filepath.Join(distPath, "vite.svg")); err == nil {
		r.StaticFile("/vite.svg", filepath.Join(distPath, "vite.svg"))
	}

	indexFile := filepath.Join(distPath, "index.html")
	r.GET("/", func(c *gin.Context) {
		c.File(indexFile)
	})

	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"message": "endpoint não encontrado"})
			return
		}
		c.File(indexFile)
	})
}

func resolveFrontendDist() string {
	candidates := []string{
		"../frontend/dist",
		"frontend/dist",
	}

	for _, candidate := range candidates {
		indexPath := filepath.Join(candidate, "index.html")
		if info, err := os.Stat(indexPath); err == nil && !info.IsDir() {
			abs, err := filepath.Abs(candidate)
			if err != nil {
				return candidate
			}
			return abs
		}
	}

	return ""
}
