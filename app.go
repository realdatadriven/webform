package main

import (
	"context"
	"fmt"

	"webform/internal/data"
	"webform/internal/database"
)

// App struct
type App struct {
	ctx  context.Context
	db   *database.DB
	data *data.Service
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
}

func (a *App) shutdown(ctx context.Context) {
	if a.db != nil {
		_ = a.db.Close()
	}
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
