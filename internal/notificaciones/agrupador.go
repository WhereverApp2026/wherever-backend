package notificaciones

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Agrupador avisa una sola vez por persona, tipo y objeto cada GroupEvery (nv-83): el primer
// me gusta o comentario avisa y los siguientes dentro del lapso no. La reserva vive en MongoDB
// (`notificaciones_agrupadas`), así que vale entre instancias y sin Redis.
type Agrupador struct {
	repo  *Repository
	n     Notifier
	every time.Duration
	log   *slog.Logger
	now   func() time.Time
}

// NewAgrupador recibe el repositorio y el Notifier por constructor; con n nulo no avisa.
func NewAgrupador(repo *Repository, n Notifier, log *slog.Logger) *Agrupador {
	if n == nil {
		n = Noop{}
	}
	if log == nil {
		log = slog.Default()
	}
	return &Agrupador{repo: repo, n: n, every: GroupEvery, log: log, now: time.Now}
}

// WithReloj fija el reloj (pruebas del lapso).
func (a *Agrupador) WithReloj(now func() time.Time) *Agrupador {
	a.now = now
	return a
}

// Emit avisa `kind` a `to` sobre `objeto` (p. ej. `momento:<id>`) si no se avisó en el lapso.
// Como Notifier.Emit, nunca falla: un error queda en el log sin datos.
func (a *Agrupador) Emit(ctx context.Context, to bson.ObjectID, kind, objeto string, data map[string]string) {
	if a == nil {
		return
	}
	ok, err := a.repo.ClaimGroup(ctx, to, kind+":"+objeto, a.now().UTC(), a.every)
	if err != nil {
		a.log.WarnContext(ctx, "notificaciones: no se reservó el aviso agrupado", slog.String("evento", "aviso_fallido"), slog.String("tipo", kind))
		return
	}
	if ok {
		a.n.Emit(ctx, to, kind, data)
	}
}

// OnceTope es Once con un tope al día por persona y tipo (nv-106): reserva primero el objeto y
// después uno de los `tope` lugares de `dia`; si ya no hay lugar, no avisa (y el objeto queda
// reservado: no se vuelve a intentar ese día). Las reservas viven OnceKeep en MongoDB.
func (a *Agrupador) OnceTope(ctx context.Context, to bson.ObjectID, kind, objeto, dia string, tope int, data map[string]string) bool {
	if a == nil || !a.reservar(ctx, to, kind, kind+":"+objeto) {
		return false
	}
	for i := 1; i <= tope; i++ {
		if a.reservar(ctx, to, kind, kind+":"+dia+":"+strconv.Itoa(i)) {
			a.n.Emit(ctx, to, kind, data)
			return true
		}
	}
	return false
}

func (a *Agrupador) reservar(ctx context.Context, to bson.ObjectID, kind, key string) bool {
	ok, err := a.repo.ClaimGroup(ctx, to, key, a.now().UTC(), OnceKeep)
	if err != nil {
		a.log.WarnContext(ctx, "notificaciones: no se reservó el aviso único", slog.String("evento", "aviso_fallido"), slog.String("tipo", kind))
		return false
	}
	return ok
}

// Once avisa `kind` a `to` sobre `objeto` una sola vez (nv-86: reseña pendiente, cupón por
// vencer, hora de salir): la reserva dura OnceKeep, más que la ventana de cada tarea, así que
// correr la tarea otra vez o en la otra instancia no repite el aviso.
func (a *Agrupador) Once(ctx context.Context, to bson.ObjectID, kind, objeto string, data map[string]string) bool {
	if a == nil {
		return false
	}
	ok, err := a.repo.ClaimGroup(ctx, to, kind+":"+objeto, a.now().UTC(), OnceKeep)
	if err != nil {
		a.log.WarnContext(ctx, "notificaciones: no se reservó el aviso único", slog.String("evento", "aviso_fallido"), slog.String("tipo", kind))
		return false
	}
	if ok {
		a.n.Emit(ctx, to, kind, data)
	}
	return ok
}
