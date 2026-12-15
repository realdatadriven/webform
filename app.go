package main

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"webform/internal/browser"
	"webform/internal/data"
	"webform/internal/database"
	"webform/internal/websites"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed frontend/templates/*.html
var templates embed.FS

// App struct
type App struct {
	ctx           context.Context
	db            *database.DB
	data          *data.Service
	websites      *websites.Service
	browser       *browser.Manager
	views         *template.Template
	fieldIndex    atomic.Int64
	workflowRunMu sync.Mutex
	workflowRunID atomic.Int64
	workflowRuns  map[int64]*workflowRun
	apiServer     *http.Server
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	db, err := database.Open("")
	if err != nil {
		panic(fmt.Sprintf("initialize database: %v", err))
	}
	a.db = db
	a.data = data.NewService(db)
	configDir, err := os.UserConfigDir()
	if err != nil {
		panic(fmt.Sprintf("resolve browser profile directory: %v", err))
	}
	a.websites = websites.NewService(db, filepath.Join(configDir, "webform", "browser-profiles"))
	a.browser = browser.NewManager()
	a.workflowRuns = make(map[int64]*workflowRun)
	a.views = template.Must(template.ParseFS(templates, "frontend/templates/*.html"))
	a.fieldIndex.Store(0)
	if runtime.Environment(ctx).BuildType == "dev" {
		listener, err := net.Listen("tcp", "127.0.0.1:34116")
		if err != nil {
			panic(fmt.Sprintf("listen for development frontend requests: %v", err))
		}
		a.apiServer = &http.Server{Handler: a.handler()}
		go func() {
			if err := a.apiServer.Serve(listener); err != nil && err != http.ErrServerClosed {
				log.Printf("development frontend server: %v", err)
			}
		}()
	}
}

func (a *App) shutdown(ctx context.Context) {
	if a.browser != nil {
		a.browser.Close()
	}
	if a.apiServer != nil {
		if err := a.apiServer.Close(); err != nil {
			log.Printf("stop development frontend server: %v", err)
		}
	}
	if a.db != nil {
		if err := a.db.Close(); err != nil {
			log.Printf("close database: %v", err)
		}
	}
}

func (a *App) handler() http.Handler {
	return &webHandler{app: a}
}

func (a *App) ListEntities() ([]data.Entity, error) {
	if a.data == nil {
		return nil, fmt.Errorf("application is not initialized")
	}
	return a.data.ListEntities(a.ctx)
}

func (a *App) CreateEntity(entity data.Entity, fields []data.Field) (data.Entity, error) {
	if a.data == nil {
		return data.Entity{}, fmt.Errorf("application is not initialized")
	}
	return a.data.CreateEntity(a.ctx, entity, fields)
}

func (a *App) ListFields(entityID int64) ([]data.Field, error) {
	if a.data == nil {
		return nil, fmt.Errorf("application is not initialized")
	}
	return a.data.ListFields(a.ctx, entityID)
}

func (a *App) CreateRecord(entityID int64, values map[string]interface{}) (int64, error) {
	if a.data == nil {
		return 0, fmt.Errorf("application is not initialized")
	}
	return a.data.CreateRecord(a.ctx, entityID, values)
}

func (a *App) ListRecords(entityID int64) ([]map[string]interface{}, error) {
	if a.data == nil {
		return nil, fmt.Errorf("application is not initialized")
	}
	return a.data.ListRecords(a.ctx, entityID)
}
