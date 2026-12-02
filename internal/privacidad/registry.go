// Package privacidad es la mecánica de los derechos ARCO (hoja A1, spec nv-05): cada módulo
// registra su Purger y su Exporter. Borrar la cuenta corre los Purger en el momento (nv-104);
// el trabajo nocturno reintenta los borrados incompletos y arma las exportaciones. No importa a ningún módulo: todo llega por interfaces.
package privacidad

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Purger borra los datos de un módulo para un usuario.
type Purger interface {
	Name() string
	// PurgeHistory borra el historial de uso ("Borrar mi historial") y conserva la cuenta.
	PurgeHistory(ctx context.Context, userID bson.ObjectID) error
	// PurgeAccount borra todo lo del usuario (borrado definitivo, nv-104: en el momento).
	PurgeAccount(ctx context.Context, userID bson.ObjectID) error
}

// Exporter devuelve los datos de un módulo para "Descargar mis datos".
type Exporter interface {
	Name() string
	Export(ctx context.Context, userID bson.ObjectID) (any, error)
}

// Registry guarda los Purger y Exporter en el orden en que se registran. Se arma al arrancar
// (main) y después solo se lee: no es estado global ni cambia por petición.
type Registry struct {
	purgers   []Purger
	last      []Purger
	exporters []Exporter
}

// NewRegistry crea un registro vacío.
func NewRegistry() *Registry { return &Registry{} }

// RegisterPurger agrega un Purger; corre después de los ya registrados.
func (r *Registry) RegisterPurger(p Purger) { r.purgers = append(r.purgers, p) }

// RegisterLast agrega un Purger que corre al final y, al borrar la cuenta, solo si todos los
// demás terminaron bien (nv-104): es el documento del usuario, la marca que deja la cuenta
// pendiente para que el trabajo nocturno reintente lo que falló.
func (r *Registry) RegisterLast(p Purger) { r.last = append(r.last, p) }

// RegisterExporter agrega un Exporter.
func (r *Registry) RegisterExporter(e Exporter) { r.exporters = append(r.exporters, e) }

// PurgeHistory corre todos los Purger en orden. El error de uno no corta a los demás: se
// devuelven todos juntos con el nombre del módulo.
func (r *Registry) PurgeHistory(ctx context.Context, userID bson.ObjectID) error {
	run := func(p Purger) error { return p.PurgeHistory(ctx, userID) }
	return errors.Join(each(r.purgers, run), each(r.last, run))
}

// PurgeAccount es como PurgeHistory, pero borra la cuenta completa. Si un módulo falla, los
// de RegisterLast no corren y la cuenta queda pendiente para el reintento.
func (r *Registry) PurgeAccount(ctx context.Context, userID bson.ObjectID) error {
	run := func(p Purger) error { return p.PurgeAccount(ctx, userID) }
	if err := each(r.purgers, run); err != nil {
		return err
	}
	return each(r.last, run)
}

func each(purgers []Purger, run func(Purger) error) error {
	var errs []error
	for _, p := range purgers {
		if err := run(p); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p.Name(), err))
		}
	}
	return errors.Join(errs...)
}

// Export arma `{modulo: datos}` con todos los Exporter; los que fallan se reportan y los
// demás se incluyen igual.
func (r *Registry) Export(ctx context.Context, userID bson.ObjectID) (map[string]any, error) {
	out := make(map[string]any, len(r.exporters))
	var errs []error
	for _, e := range r.exporters {
		data, err := e.Export(ctx, userID)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", e.Name(), err))
			continue
		}
		out[e.Name()] = data
	}
	return out, errors.Join(errs...)
}
