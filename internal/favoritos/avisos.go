package favoritos

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/notificaciones"
)

// Aviso «tu favorito abrió» (nv-106): una tarea del barrido de avisos de nv-86.
const (
	// AbiertoVentana es cuánto mira hacia atrás cada corrida: dos barridos, por si uno falla.
	AbiertoVentana = 10 * time.Minute
	// AbiertoDesdeHora y AbiertoHastaHora acotan el aviso a 07:00–21:59 de México.
	AbiertoDesdeHora = 7
	AbiertoHastaHora = 22
	// AbiertoPorDia es el tope de avisos por persona y día.
	AbiertoPorDia = 3
	// MaxNegociosAbiertos y MaxSeguidores acotan una corrida; el resto lo toma la siguiente.
	MaxNegociosAbiertos = 200
	MaxSeguidores       = 2000
)

// Aperturas son los negocios visibles que abren en un rango; lo cumple *negocios.Repository.
type Aperturas interface {
	AbrenEntre(ctx context.Context, desde, hasta time.Time, limit int) ([]negocios.Business, error)
}

// UnicoConTope avisa una vez por objeto con un tope al día; lo cumple *notificaciones.Agrupador.
type UnicoConTope interface {
	OnceTope(ctx context.Context, to bson.ObjectID, kind, objeto, dia string, tope int, data map[string]string) bool
}

// AvisoAbierto es la tarea del barrido que avisa a quien tiene el negocio en favoritos.
type AvisoAbierto struct {
	repo      *Repository
	aperturas Aperturas
	unico     UnicoConTope
}

// NewAvisoAbierto recibe el repositorio, los negocios y el aviso único por constructor.
func NewAvisoAbierto(repo *Repository, aperturas Aperturas, unico UnicoConTope) *AvisoAbierto {
	return &AvisoAbierto{repo: repo, aperturas: aperturas, unico: unico}
}

// Name identifica la tarea en el log.
func (a *AvisoAbierto) Name() string { return notificaciones.KindFavoriteOpen }

// EnHorarioAbierto dice si `now` cae de 07:00 a 21:59 en México.
func EnHorarioAbierto(now time.Time) bool {
	h := now.In(negocios.MexicoCity()).Hour()
	return h >= AbiertoDesdeHora && h < AbiertoHastaHora
}

// LlavesAbierto son el objeto (negocio y día) y el grupo del tope (día) de la reserva; el día
// es el de México.
func LlavesAbierto(negocio bson.ObjectID, now time.Time) (objeto, dia string) {
	fecha := now.In(negocios.MexicoCity()).Format("2006-01-02")
	return "negocio:" + negocio.Hex() + ":" + fecha, "dia:" + fecha
}

// Avisar busca los negocios que abrieron en los últimos AbiertoVentana y avisa a quienes los
// tienen en favoritos, una vez por negocio y día y a lo más AbiertoPorDia al día.
func (a *AvisoAbierto) Avisar(ctx context.Context, now time.Time) (int, error) {
	if !EnHorarioAbierto(now) {
		return 0, nil
	}
	abiertos, err := a.aperturas.AbrenEntre(ctx, now.Add(-AbiertoVentana), now, MaxNegociosAbiertos)
	if err != nil || len(abiertos) == 0 {
		return 0, err
	}
	ids := make([]bson.ObjectID, 0, len(abiertos))
	for _, b := range abiertos {
		ids = append(ids, b.ID)
	}
	favs, err := a.repo.SeguidoresDe(ctx, ids, MaxSeguidores)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, f := range favs {
		objeto, dia := LlavesAbierto(f.TargetID, now)
		data := map[string]string{"negocio_id": f.TargetID.Hex()}
		if a.unico.OnceTope(ctx, f.UserID, notificaciones.KindFavoriteOpen, objeto, dia, AbiertoPorDia, data) {
			n++
		}
	}
	return n, nil
}

// SeguidoresDe son los favoritos de tipo negocio de esos negocios (ix_objetivo).
func (r *Repository) SeguidoresDe(ctx context.Context, ids []bson.ObjectID, limit int) ([]Favorite, error) {
	filter := bson.D{{Key: "objetivo_id", Value: bson.D{{Key: "$in", Value: ids}}}, {Key: "tipo", Value: TypeBusiness}}
	return r.find(ctx, filter, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(int64(limit)).
		SetProjection(bson.D{{Key: "usuario_id", Value: 1}, {Key: "objetivo_id", Value: 1}}))
}
