package negocios

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/WhereverApp2026/wherever-backend/internal/shared/text"
)

// Migración de nv-105: el alta y los cambios del panel ya no esperan a un administrador. Lo que
// quedó esperando antes del despliegue se publica o se aplica con `scripts/publicar-pendientes`.

// IndiceRevisionRetirado es el índice de la cola del administrador que nv-105 deja de declarar.
const IndiceRevisionRetirado = "ix_revision"

// MigracionStats cuenta lo que la migración de nv-105 encontró y lo que cambió.
type MigracionStats struct {
	EnRevision        int
	Publicados        []bson.ObjectID
	CambiosPendientes int
	CambiosAplicados  int
	IndiceRetirado    bool
}

// cambiosLegado es `cambios_pendientes` de nv-56 y nv-90, tal como quedó guardado.
type cambiosLegado struct {
	Nombre       string     `bson:"nombre,omitempty"`
	Direccion    *Direccion `bson:"direccion,omitempty"`
	Ubicacion    *Location  `bson:"ubicacion,omitempty"`
	Experiencias []string   `bson:"experiencias,omitempty"`
	AnioApertura int        `bson:"anio_apertura,omitempty"`
	WhatsApp     *string    `bson:"whatsapp,omitempty"`
	Redes        *Redes     `bson:"redes,omitempty"`
}

// set arma el `$set` que aplica los cambios: el mismo que hacía el administrador al aprobarlos.
func (c cambiosLegado) set() bson.D {
	set := bson.D{}
	if c.Nombre != "" {
		set = append(set, bson.E{Key: "nombre", Value: c.Nombre}, bson.E{Key: "nombre_normalizado", Value: text.Normalize(c.Nombre)})
	}
	if c.Direccion != nil {
		set = append(set, bson.E{Key: "direccion", Value: *c.Direccion})
	}
	if c.Ubicacion != nil {
		set = append(set, bson.E{Key: "ubicacion", Value: *c.Ubicacion})
	}
	if c.Experiencias != nil {
		set = append(set, bson.E{Key: "experiencias", Value: c.Experiencias})
	}
	if c.AnioApertura != 0 {
		set = append(set, bson.E{Key: "anio_apertura", Value: c.AnioApertura})
	}
	if c.WhatsApp != nil {
		set = append(set, bson.E{Key: "whatsapp", Value: *c.WhatsApp})
	}
	if c.Redes != nil {
		set = append(set, bson.E{Key: "redes", Value: *c.Redes})
	}
	return set
}

// PublicarPendientes publica los negocios en `en_revision`, aplica los `cambios_pendientes` y
// retira `ix_revision`. Es idempotente: una segunda corrida no encuentra nada. Sin apply solo
// cuenta. Los negocios dados de baja no se publican. `Publicados` son los ids que pasaron a
// `aprobado`, para programar el borrado de su INE.
func (r *Repository) PublicarPendientes(ctx context.Context, now time.Time, apply bool) (MigracionStats, error) {
	var st MigracionStats
	vivos := bson.E{Key: "eliminado_en", Value: bson.D{{Key: "$exists", Value: false}}}
	revision := bson.D{{Key: "estado", Value: StatusReview}, vivos}
	ids, err := r.idsDe(ctx, revision)
	if err != nil {
		return st, err
	}
	st.EnRevision = len(ids)
	if apply {
		for _, id := range ids {
			res, err := r.col.UpdateOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "estado", Value: StatusReview}}, bson.D{
				{Key: "$set", Value: bson.D{{Key: "estado", Value: StatusApproved}, {Key: "paso_alta", Value: StepComplete},
					{Key: "revision.revisado_en", Value: now}, {Key: "actualizado_en", Value: now}}},
				{Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}},
			})
			if err != nil {
				return st, err
			}
			if res.ModifiedCount == 1 {
				st.Publicados = append(st.Publicados, id)
			}
		}
	}
	if err := r.aplicarCambios(ctx, now, apply, &st); err != nil {
		return st, err
	}
	st.IndiceRetirado, err = r.retirarIndice(ctx, apply)
	return st, err
}

func (r *Repository) idsDe(ctx context.Context, filter bson.D) ([]bson.ObjectID, error) {
	cur, err := r.col.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		ID bson.ObjectID `bson:"_id"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	out := make([]bson.ObjectID, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.ID)
	}
	return out, nil
}

// aplicarCambios aplica y quita `cambios_pendientes` de cada negocio, uno por uno.
func (r *Repository) aplicarCambios(ctx context.Context, now time.Time, apply bool, st *MigracionStats) error {
	cur, err := r.col.Find(ctx, bson.D{{Key: "cambios_pendientes", Value: bson.D{{Key: "$exists", Value: true}}}})
	if err != nil {
		return err
	}
	var rows []struct {
		ID      bson.ObjectID `bson:"_id"`
		Cambios cambiosLegado `bson:"cambios_pendientes"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return err
	}
	st.CambiosPendientes = len(rows)
	if !apply {
		return nil
	}
	for _, row := range rows {
		set := append(row.Cambios.set(), bson.E{Key: "actualizado_en", Value: now})
		res, err := r.col.UpdateOne(ctx, bson.D{{Key: "_id", Value: row.ID}, {Key: "cambios_pendientes", Value: bson.D{{Key: "$exists", Value: true}}}},
			bson.D{{Key: "$set", Value: set}, {Key: "$unset", Value: bson.D{{Key: "cambios_pendientes", Value: ""}}},
				{Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}}})
		if err != nil {
			return err
		}
		st.CambiosAplicados += int(res.ModifiedCount)
	}
	return nil
}

// retirarIndice borra `ix_revision` si existe. Dice si existía.
func (r *Repository) retirarIndice(ctx context.Context, apply bool) (bool, error) {
	specs, err := r.col.Indexes().ListSpecifications(ctx)
	if err != nil {
		return false, err
	}
	existe := false
	for _, s := range specs {
		if s.Name == IndiceRevisionRetirado {
			existe = true
		}
	}
	if !existe || !apply {
		return existe, nil
	}
	err = r.col.Indexes().DropOne(ctx, IndiceRevisionRetirado)
	var cmd mongo.CommandError
	if errors.As(err, &cmd) && cmd.Name == "IndexNotFound" {
		return true, nil
	}
	return true, err
}
