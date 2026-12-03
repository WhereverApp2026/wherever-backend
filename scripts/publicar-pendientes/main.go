// Command publicar-pendientes migra lo que esperaba a un administrador antes de nv-105: publica
// los negocios en `en_revision`, aplica los `cambios_pendientes` del panel, programa el borrado
// de la INE y el comprobante de los publicados a 90 días y retira el índice `ix_revision`. Es
// idempotente. Sin `-aplicar` solo cuenta. Lee MONGO_URI del entorno o de .env. Imprime solo
// conteos. Después, `go run ./scripts/recalcular-embeddings` calcula los vectores que falten.
//
//	go run ./scripts/publicar-pendientes            # modo de prueba: solo cuenta
//	go run ./scripts/publicar-pendientes -aplicar   # publica y aplica
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/platform/config"
	"github.com/WhereverApp2026/wherever-backend/internal/platform/mongo"
)

const timeout = 5 * time.Minute

func main() {
	apply := flag.Bool("aplicar", false, "publica y aplica de verdad; sin él solo cuenta")
	flag.Parse()
	st, err := run(*apply)
	if err != nil {
		fmt.Fprintln(os.Stderr, "publicar-pendientes:", err)
		os.Exit(1)
	}
	mode := "prueba (sin cambios)"
	if *apply {
		mode = "aplicado"
	}
	fmt.Printf("publicar-pendientes: %s; %d en revisión, %d publicados; %d con cambios pendientes, %d aplicados; ix_revision presente: %t\n",
		mode, st.EnRevision, len(st.Publicados), st.CambiosPendientes, st.CambiosAplicados, st.IndiceRetirado)
}

func run(apply bool) (negocios.MigracionStats, error) {
	if err := config.LoadDotEnv(".env"); err != nil {
		return negocios.MigracionStats{}, err
	}
	uri := os.Getenv(config.KeyMongoURI)
	if uri == "" {
		return negocios.MigracionStats{}, errors.New("falta " + config.KeyMongoURI)
	}
	client, err := mongo.New(uri)
	if err != nil {
		return negocios.MigracionStats{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	defer func() { _ = client.Close(context.Background()) }()
	return publicar(ctx, client.DB(), apply)
}
