package panel

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
)

// Los datos de nv-90 se aplican al momento (nv-105); vacíos quitan WhatsApp y redes.
func TestDatosSet_DatosDelNegocio(t *testing.T) {
	now := time.Date(2026, 11, 23, 18, 0, 0, 0, time.UTC)
	set, fields := datosSet(PerfilRequest{Experiencias: &[]string{"cena", "romantico"}, AnioApertura: ptr(1998),
		WhatsApp: ptr("+52 773 123 4567"), Redes: &negocios.Redes{Instagram: " cafe "}}, now)
	assert.Empty(t, fields)
	m := valores(set)
	assert.Equal(t, []string{"cena", "romantico"}, m["experiencias"])
	assert.Equal(t, 1998, m["anio_apertura"])
	assert.Equal(t, "+527731234567", m["whatsapp"])
	assert.Equal(t, negocios.Redes{Instagram: "cafe"}, m["redes"])

	set, _ = datosSet(PerfilRequest{WhatsApp: ptr("")}, now)
	assert.Equal(t, "", valores(set)["whatsapp"], "vacío quita el WhatsApp")

	set, _ = datosSet(PerfilRequest{}, now)
	assert.Empty(t, set, "lo que no viene no se toca")

	_, fields = datosSet(PerfilRequest{Experiencias: &[]string{"brunch"}, AnioApertura: ptr(2030), WhatsApp: ptr("7731234567"),
		Redes: &negocios.Redes{SitioWeb: "javascript:alert(1)"}}, now)
	campos := []string{}
	for _, f := range fields {
		campos = append(campos, f.Field)
	}
	assert.ElementsMatch(t, []string{"experiencias", "anio_apertura", "whatsapp", "redes.sitio_web"}, campos)
}

func TestPerfilResponse_Datos(t *testing.T) {
	wa := "+527731234567"
	out := perfilResponse(negocios.Business{Experiencias: []string{"cena"}, WhatsApp: wa})
	assert.Equal(t, []string{"cena"}, out.Experiencias)
	assert.Equal(t, wa, out.WhatsApp)
}
