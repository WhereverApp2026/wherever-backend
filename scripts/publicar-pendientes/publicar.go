package main

import (
	"context"
	"time"

	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/expediente"
)

// publicar corre la migración y programa el borrado del expediente de los recién publicados,
// como al publicar desde la app.
func publicar(ctx context.Context, db *mongodriver.Database, apply bool) (negocios.MigracionStats, error) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	st, err := negocios.NewRepository(db).PublicarPendientes(ctx, now, apply)
	if err != nil {
		return st, err
	}
	exp := expediente.NewRepository(db)
	for _, id := range st.Publicados {
		if err := exp.ProgramarBorrado(ctx, id, expediente.TiposArchivo, now.Add(expediente.RetencionINE)); err != nil {
			return st, err
		}
	}
	return st, nil
}
