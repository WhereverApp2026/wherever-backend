package panel

import (
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/shared/apperr"
)

// Datos del negocio de la maqueta (spec nv-90) en el perfil: se aplican al momento (nv-105).

// WithTexto conecta la revisión de palabras bloqueadas de nombre, descripción y redes (nv-43).
func (s *Service) WithTexto(t negocios.TextoProhibido) *Service {
	s.texto = t
	return s
}

// datosSet valida los datos de nv-90 que vienen y arma su `$set`; WhatsApp o redes vacíos los
// quitan.
func datosSet(req PerfilRequest, now time.Time) (bson.D, []apperr.FieldError) {
	set := bson.D{}
	var fields []apperr.FieldError
	if req.Experiencias != nil {
		fields = append(fields, negocios.ValidateExperiencias(*req.Experiencias)...)
		set = append(set, bson.E{Key: "experiencias", Value: slices.Clone(*req.Experiencias)})
	}
	if req.AnioApertura != nil {
		fields = append(fields, negocios.ValidateAnioApertura(*req.AnioApertura, now)...)
		set = append(set, bson.E{Key: "anio_apertura", Value: *req.AnioApertura})
	}
	if req.WhatsApp != nil {
		numero := negocios.NormalizeWhatsApp(*req.WhatsApp)
		fields = append(fields, negocios.ValidateWhatsApp(numero)...)
		set = append(set, bson.E{Key: "whatsapp", Value: numero})
	}
	if req.Redes != nil {
		r := negocios.NormalizeRedes(*req.Redes)
		fields = append(fields, negocios.ValidateRedes(r)...)
		set = append(set, bson.E{Key: "redes", Value: r})
	}
	return set, fields
}

// revisarTextos pasa nombre, descripción y redes nuevos por las palabras bloqueadas.
func (s *Service) revisarTextos(ctx context.Context, req PerfilRequest) error {
	var campos []negocios.CampoTexto
	if req.Nombre != nil {
		campos = append(campos, negocios.CampoTexto{Campo: "nombre", Texto: *req.Nombre})
	}
	if req.Descripcion != nil {
		campos = append(campos, negocios.CampoTexto{Campo: "descripcion", Texto: *req.Descripcion})
	}
	if err := negocios.RevisarTextos(ctx, s.texto, campos...); err != nil {
		return err
	}
	if req.Redes == nil {
		return nil
	}
	return negocios.RevisarRedes(ctx, s.texto, negocios.NormalizeRedes(*req.Redes))
}
