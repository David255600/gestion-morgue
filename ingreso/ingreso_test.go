package ingreso

import "testing"

// TestGestionIngresos verifica el almacenamiento y consulta
// de registros mediante el mapa ingresos.
func TestGestionIngresos(t *testing.T) {

	// Registrar un ingreso de prueba.
	codigoCaso := "CASO-001"
	ingresos[codigoCaso] = "MUERTE_VIOLENTA"

	// Consultar el ingreso registrado.
	resultado, existe := ingresos[codigoCaso]

	if !existe {
		t.Fatal("Error: no se encontro el ingreso registrado")
	}

	// Comprobar que la informacion almacenada sea correcta.
	if resultado != "MUERTE_VIOLENTA" {
		t.Fatalf("Resultado incorrecto: %s", resultado)
	}

	t.Log("Ingreso registrado y consultado correctamente.")
}
