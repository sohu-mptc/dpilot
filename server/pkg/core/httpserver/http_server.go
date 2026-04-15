package httpserver

import (
	"github.com/gin-gonic/gin"
	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/httpserver/handlers"
	"github.com/sohu-mptc/dpilot/server/pkg/core/httpserver/middleware"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"k8s.io/klog/v2"

	"fmt"
	"io"
)

type DPilotHttpServer struct {
	httpPort             int32
	jwtSecret            string
	dpilotDB             *dpilotdb.DPilotDB
	dpCmdHandler         *handlers.DPCmdHandler
	difyFuncHandler      *handlers.DifyFuncHandler
	userHandler          *handlers.UserHandler
	teamHandler          *handlers.TeamHandler
	serviceConfigHandler *handlers.ServiceConfigHandler
	jobHandler           *handlers.JobHandler
}

func NewDPilotHttpServer(
	httpPort int32,
	dpilotDB *dpilotdb.DPilotDB,
	difyDB *dpilotdb.DifyDB,
	config *configuration.EnvConfig) *DPilotHttpServer {
	return &DPilotHttpServer{
		httpPort:             httpPort,
		jwtSecret:            config.Jwt.Secret,
		dpilotDB:             dpilotDB,
		dpCmdHandler:         handlers.NewDPCmdHandler(dpilotDB, difyDB),
		difyFuncHandler:      handlers.NewDifyFuncHandler(dpilotDB, difyDB),
		userHandler:          handlers.NewUserHandler(dpilotDB, config),
		teamHandler:          handlers.NewTeamHandler(dpilotDB),
		serviceConfigHandler: handlers.NewServiceConfigHandler(dpilotDB, config),
		jobHandler:           handlers.NewJobHandler(dpilotDB),
	}
}

func (m *DPilotHttpServer) Start() {
	go m.run(m.httpPort)
}

func (m *DPilotHttpServer) run(port int32) {
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard
	router := gin.Default()

	// Global middleware
	router.Use(middleware.CORSMiddleware())

	// Public route group
	publicGroup := router.Group("/v1/api")
	{
		// Public authentication related endpoints
		publicGroup.POST("/login", m.userHandler.Login)
		publicGroup.GET("/login-meta", m.userHandler.GetLoginMeta)
	}

	// Route group requiring JWT authentication
	authGroup := router.Group("/v1/api")
	authGroup.Use(middleware.AuthMiddleware(m.jwtSecret))
	{
		// Current user related
		authGroup.POST("/change-password", m.userHandler.ChangePassword)
		authGroup.GET("/users", m.userHandler.GetAllUsers)
		authGroup.PUT("/users/:id", m.userHandler.UpdateUser)
		authGroup.DELETE("/users/:id", m.userHandler.DeleteUser)
		authGroup.POST("/users/:id/reset-password", m.userHandler.ResetPassword)
		authGroup.POST("/users/invite", m.userHandler.InviteUserToTeam)

		// Service configuration
		authGroup.GET("/config/dify", m.serviceConfigHandler.GetDifyConfig)
		authGroup.POST("/config/dify", m.serviceConfigHandler.SaveDifyConfig)
		authGroup.POST("/config/dify/test", m.serviceConfigHandler.TestDifyConnection)
		authGroup.GET("/config/n8n", m.serviceConfigHandler.GetN8NConfig)
		authGroup.POST("/config/n8n", m.serviceConfigHandler.SaveN8NConfig)
		authGroup.POST("/config/n8n/test", m.serviceConfigHandler.TestN8NConnection)
		authGroup.GET("/config/dpilotdb", m.serviceConfigHandler.GetDPilotDBConfig)

		// Job management
		authGroup.GET("/jobs", m.jobHandler.GetJobs)
		authGroup.POST("/jobs", m.jobHandler.CreateJob)
		authGroup.PUT("/jobs/:id", m.jobHandler.UpdateJob)
		authGroup.DELETE("/jobs/:id", m.jobHandler.DeleteJob)
		authGroup.POST("/jobs/:id/status", m.jobHandler.UpdateJobStatus)
		authGroup.POST("/jobs/batch-delete", m.jobHandler.BatchDeleteJobs)
		authGroup.GET("/jobs/:jobId/progress", m.jobHandler.GetJobExecutionProgress)
		authGroup.GET("/jobs/:jobId/progress-list", m.jobHandler.GetJobExecutionProgressList)

		// Routes requiring admin permission
		adminGroup := authGroup.Group("/admin")
		adminGroup.Use(middleware.AdminMiddleware())

		// User management
		authGroup.GET("/users/invite-candidates", m.userHandler.GetInviteCandidates)
		adminGroup.GET("/users", m.userHandler.GetAllUsers)
		adminGroup.POST("/users", m.userHandler.CreateUser)

		// Team management
		adminGroup.GET("/teams", m.teamHandler.GetAllTeams)
		adminGroup.POST("/teams", m.teamHandler.CreateTeam)
		adminGroup.PUT("/teams/:name", m.teamHandler.UpdateTeam)
		adminGroup.DELETE("/teams/:name", m.teamHandler.DeleteTeam)
	}

	// run http server
	if err := router.Run(fmt.Sprintf(":%d", port)); err != nil {
		klog.Fatal("RunDPilotHttpServerFailed", "Port", port)
	}
}
