package alta

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
)

// conflictoReservasFuturas es el mismo código que da la baja del negocio (nv-56).
const conflictoReservasFuturas = "reservas_futuras"

// BloqueoBorrado frena el borrado de la cuenta de quien tiene un negocio con reservas activas
// por delante (nv-104): igual que la baja del negocio, primero se atienden o cancelan. Cumple
// account.BloqueoBorrado.
type BloqueoBorrado struct {
	repo    *negocios.Repository
	futuras negocios.ReservasFuturas
}

// NewBloqueoBorrado recibe el repositorio de negocios y la consulta de reservas de nv-59.
func NewBloqueoBorrado(repo *negocios.Repository, futuras negocios.ReservasFuturas) BloqueoBorrado {
	return BloqueoBorrado{repo: repo, futuras: futuras}
}

// BloqueaBorrado devuelve "reservas_futuras" si algún negocio no eliminado de la persona tiene
// reservas activas desde `now`; "" si no.
func (b BloqueoBorrado) BloqueaBorrado(ctx context.Context, userID bson.ObjectID, now time.Time) (string, error) {
	rows, err := b.repo.ListByOwner(ctx, userID)
	if err != nil {
		return "", err
	}
	for _, n := range rows {
		hay, err := b.futuras.HayReservasFuturas(ctx, n.ID, now)
		if err != nil {
			return "", err
		}
		if hay {
			return conflictoReservasFuturas, nil
		}
	}
	return "", nil
}
