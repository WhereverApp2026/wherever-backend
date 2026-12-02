package rutas_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/WhereverApp2026/wherever-backend/internal/rutas"
)

// HeiGIT retiró api.openrouteservice.org (410 desde el 2026-11-24, spec nv-103).
func TestORSURL_DominioDeHeiGIT(t *testing.T) {
	assert.Equal(t, "https://api.heigit.org/openrouteservice", rutas.ORSURL)
}
