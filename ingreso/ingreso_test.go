package ingreso

import (
	"strings"
	"testing"
)

// TestGestionIngresos comprueba el registro, consulta y actualizacion.
func TestGestionIngresos(t *testing.T) {

	// Limpiar los registros para iniciar la prueba.
	ingresos = make(map[string]*Ingreso)

	// Registrar un nuevo ingreso.
	err := RegistrarIngreso(
		"CASO-001",
		"REF-001",
		"2026-12-07",
		"MUERTE_VIOLENTA",
	)

	if err != nil {
		t.Fatalf("Error al registrar: %v", err)
	}

	// Comprobar que no se permitan codigos duplicados.
	err = RegistrarIngreso(
		"CASO-001",
		"REF-002",
		"2026-12-07",
		"HOSPITALARIO",
	)

	if err == nil {
		t.Fatal("Se permitio registrar un codigo duplicado")
	}

	// Consultar el ingreso registrado.
	resumen, err := ConsultarIngreso("CASO-001")

	if err != nil {
		t.Fatalf("Error al consultar: %v", err)
	}

	if !strings.Contains(resumen, "MUERTE_VIOLENTA") {
		t.Fatal("El resumen no contiene la procedencia")
	}

	// Actualizar el estado del ingreso.
	err = ActualizarEstadoIngreso(
		"CASO-001",
		"EN_NECROIDENTIFICACION",
	)

	if err != nil {
		t.Fatalf("Error al actualizar: %v", err)
	}

	// Comprobar que el nuevo estado se haya guardado.
	resumen, err = ConsultarIngreso("CASO-001")

	if err != nil {
		t.Fatalf("Error en la segunda consulta: %v", err)
	}

	if !strings.Contains(resumen, "EN_NECROIDENTIFICACION") {
		t.Fatal("El estado no se actualizo correctamente")
	}

	t.Log("Registro, consulta y actualizacion comprobados correctamente.")
	// Comprobar que no se acepte una procedencia incorrecta.
	err = RegistrarIngreso(
		"CASO-002",
		"REF-002",
		"2026-12-07",
		"DESCONOCIDO",
	)

	if err == nil {
		t.Fatal("Se permitio una procedencia no autorizada")
	}

	// Comprobar que no se actualice un ingreso inexistente.
	err = ActualizarEstadoIngreso(
		"CASO-999",
		"EN_NECROIDENTIFICACION",
	)

	if err == nil {
		t.Fatal("Se permitio actualizar un ingreso inexistente")
	}
}
