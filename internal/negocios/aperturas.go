package negocios

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// AbreEntre dice si el negocio pasa de cerrado a abierto en algún minuto de (desde, hasta]
// según `horario_min` en hora de México (nv-106). Un negocio de 24 h o una ventana pegada a
// la anterior (13:00–17:00 y 17:00–22:00) no abren: ya estaban abiertos el minuto antes.
func AbreEntre(windows []VentanaMin, desde, hasta time.Time) bool {
	for t := desde.Truncate(time.Minute).Add(time.Minute); !t.After(hasta); t = t.Add(time.Minute) {
		if OpenAt(windows, t) && !OpenAt(windows, t.Add(-time.Minute)) {
			return true
		}
	}
	return false
}

// rangoApertura filtra los negocios con una ventana cuyo `desde` cae en (desde, hasta] en hora
// de México; si el rango cruza la medianoche, une los dos días.
func rangoApertura(desde, hasta time.Time) bson.E {
	d1, m1 := localMinute(desde)
	d2, m2 := localMinute(hasta)
	ventana := func(dia int, rango bson.D) bson.D {
		return bson.D{{Key: "horario_min", Value: bson.D{{Key: "$elemMatch", Value: bson.D{{Key: "dia", Value: dia}, {Key: "desde", Value: rango}}}}}}
	}
	if d1 == d2 {
		return bson.E{Key: "$or", Value: bson.A{ventana(d1, bson.D{{Key: "$gt", Value: m1}, {Key: "$lte", Value: m2}})}}
	}
	return bson.E{Key: "$or", Value: bson.A{
		ventana(d1, bson.D{{Key: "$gt", Value: m1}}),
		ventana(d2, bson.D{{Key: "$lte", Value: m2}}),
	}}
}

// AbrenEntre trae hasta `limit` negocios visibles que abren en (desde, hasta]: la consulta
// toma las ventanas que empiezan en el rango y AbreEntre quita las que siguen a otra abierta.
// Sin índice propio: la colección es chica y el barrido corre cada 5 minutos.
func (r *Repository) AbrenEntre(ctx context.Context, desde, hasta time.Time, limit int) ([]Business, error) {
	filter := append(VisibleFilter(), rangoApertura(desde, hasta))
	opts := options.Find().SetProjection(bson.D{{Key: "nombre", Value: 1}, {Key: "horario_min", Value: 1}}).
		SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(int64(limit))
	cur, err := r.col.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	var rows []Business
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	out := make([]Business, 0, len(rows))
	for _, b := range rows {
		if AbreEntre(b.ScheduleMin, desde, hasta) {
			out = append(out, b)
		}
	}
	return out, nil
}
