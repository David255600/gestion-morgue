package necroidentificacion

import (
	"testing"

	"github.com/David255600/gestion-morgue/ingreso"
)

// TestInterfazIngreso comprueba la comunicacion entre los paquetes
// ingreso y necroidentificacion mediante una interfaz.
func TestInterfazIngreso(t *testing.T) {

	identificaciones = make(map[string]string)

	// Registrar un caso en el paquete ingreso.
	err := ingreso.RegistrarIngreso(
		"CASO-INTERFAZ-001",
		"REF-001",
		"2026-12-07",
		"MUERTE_VIOLENTA",
	)
	if err != nil {
		t.Fatalf("Error al registrar el ingreso: %v", err)
	}

	// Crear el servicio que implementa la interfaz.
	consultor := ingreso.ServicioConsulta{}

	// Registrar la identificacion de un caso existente.
	err = RegistrarProcesoIdentificacion(
		consultor,
		"CASO-INTERFAZ-001",
		"HUELLAS_REGISTRO_CIVIL",
		"POSITIVO",
	)
	if err != nil {
		t.Fatalf("Error al registrar la identificacion: %v", err)
	}

	// Comprobar que se rechace un caso inexistente.
	err = RegistrarProcesoIdentificacion(
		consultor,
		"CASO-INEXISTENTE",
		"HUELLAS_REGISTRO_CIVIL",
		"NEGATIVO",
	)
	if err == nil {
		t.Fatal("Se permitio identificar un caso inexistente")
	}

	// Consultar el resultado registrado.
	resultado, err := ConsultarIdentificacion("CASO-INTERFAZ-001")
	if err != nil {
		t.Fatalf("Error al consultar la identificacion: %v", err)
	}

	if resultado != "HUELLAS_REGISTRO_CIVIL - POSITIVO" {
		t.Fatalf("Resultado incorrecto: %s", resultado)
	}

	t.Log("Interfaz entre ingreso y necroidentificacion comprobada correctamente.")
}
