package flujo

import "testing"

// TestFlujoCompleto comprueba el recorrido desde el ingreso hasta la entrega.
func TestFlujoCompleto(t *testing.T) {

	codigoCaso := "TEST-FLUJO-001"

	err := RegistrarCaso(
		codigoCaso,
		"REFERENCIA-001",
		"08-12-2026",
		"MUERTE_VIOLENTA",
	)
	if err != nil {
		t.Fatalf("error al registrar el caso: %v", err)
	}

	err = RegistrarAutopsia(
		codigoCaso,
		"08-12-2026 10:00",
		"Profesional responsable",
	)
	if err == nil {
		t.Fatal("se permitio una autopsia sin identificacion positiva")
	}

	err = RegistrarIdentificacion(codigoCaso, "HUELLAS", "POSITIVO")
	if err != nil {
		t.Fatalf("error al registrar identificacion: %v", err)
	}

	err = RegistrarAutopsia(
		codigoCaso,
		"08-12-2026 10:00",
		"Profesional responsable",
	)
	if err != nil {
		t.Fatalf("error al registrar autopsia: %v", err)
	}

	err = ConcluirAutopsia(codigoCaso)
	if err != nil {
		t.Fatalf("error al concluir autopsia: %v", err)
	}

	err = RegistrarDocumento(codigoCaso, "ACTA", "FISCALIA")
	if err != nil {
		t.Fatalf("error al registrar documento: %v", err)
	}

	err = ValidarDocumentacion(
		codigoCaso,
		"Funeraria de prueba",
		"Documentacion revisada",
		"Responsable documental",
	)
	if err != nil {
		t.Fatalf("error al validar documentacion: %v", err)
	}

	err = RegistrarTanatopraxia(
		codigoCaso,
		"Procedimiento de preparacion",
		"Responsable de tanatopraxia",
		"08-12-2026",
	)
	if err != nil {
		t.Fatalf("error al registrar tanatopraxia: %v", err)
	}

	err = RegistrarEntrega(
		codigoCaso,
		"Receptor de prueba",
		"Familiar",
		"08-12-2026",
	)
	if err == nil {
		t.Fatal("se permitio la entrega antes de concluir tanatopraxia")
	}

	err = ConcluirTanatopraxia(codigoCaso)
	if err != nil {
		t.Fatalf("error al concluir tanatopraxia: %v", err)
	}

	// Comprobar que no se permita una entrega sin nombre del receptor.
	err = RegistrarEntrega(
		codigoCaso,
		"",
		"Familiar",
		"08-12-2026",
	)
	if err == nil {
		t.Fatal("se permitio una entrega sin nombre del receptor")
	}

	// Comprobar que el caso conserve su etapa después del error.
	estado, err := ConsultarEstadoFlujo(codigoCaso)
	if err != nil {
		t.Fatalf("error al consultar el estado del caso: %v", err)
	}
	if estado != "EN_ENTREGA" {
		t.Fatalf("el estado cambio incorrectamente: se esperaba EN_ENTREGA y se obtuvo %s", estado)
	}

	// Comprobar que no se permita una entrega sin parentesco.
	err = RegistrarEntrega(
		codigoCaso,
		"Receptor de prueba",
		"",
		"08-12-2026",
	)
	if err == nil {
		t.Fatal("se permitio una entrega sin parentesco")
	}

	estado, err = ConsultarEstadoFlujo(codigoCaso)
	if err != nil {
		t.Fatalf("error al consultar el estado del caso: %v", err)
	}
	if estado != "EN_ENTREGA" {
		t.Fatalf("el estado cambio incorrectamente: se esperaba EN_ENTREGA y se obtuvo %s", estado)
	}

	// Comprobar que no se permita una entrega sin fecha.
	err = RegistrarEntrega(
		codigoCaso,
		"Receptor de prueba",
		"Familiar",
		"",
	)
	if err == nil {
		t.Fatal("se permitio una entrega sin fecha")
	}

	estado, err = ConsultarEstadoFlujo(codigoCaso)
	if err != nil {
		t.Fatalf("error al consultar el estado del caso: %v", err)
	}
	if estado != "EN_ENTREGA" {
		t.Fatalf("el estado cambio incorrectamente: se esperaba EN_ENTREGA y se obtuvo %s", estado)
	}

	// Comprobar que una entrega con todos los datos validos funcione.
	err = RegistrarEntrega(
		codigoCaso,
		"Receptor de prueba",
		"Familiar",
		"08-12-2026",
	)
	if err != nil {
		t.Fatalf("error al registrar entrega: %v", err)
	}

	estado, err = ConsultarEstadoFlujo(codigoCaso)
	if err != nil {
		t.Fatalf("error al consultar estado: %v", err)
	}

	if estado != "ENTREGADO" {
		t.Fatalf("se esperaba ENTREGADO y se obtuvo %s", estado)
	}
}

// TestIdentificacionNegativa comprueba que un resultado negativo
// detenga el flujo del caso.
func TestIdentificacionNegativa(t *testing.T) {

	codigoCaso := "TEST-FLUJO-002"

	err := RegistrarCaso(
		codigoCaso,
		"REFERENCIA-002",
		"08-12-2026",
		"TRANSITO",
	)
	if err != nil {
		t.Fatalf("error al registrar el caso: %v", err)
	}

	err = RegistrarIdentificacion(codigoCaso, "HUELLAS", "NEGATIVO")
	if err != nil {
		t.Fatalf("error al registrar identificacion negativa: %v", err)
	}

	estado, err := ConsultarEstadoFlujo(codigoCaso)
	if err != nil {
		t.Fatalf("error al consultar estado: %v", err)
	}

	if estado != "DETENIDO_IDENTIFICACION" {
		t.Fatalf("se esperaba DETENIDO_IDENTIFICACION y se obtuvo %s", estado)
	}

	err = RegistrarAutopsia(
		codigoCaso,
		"08-12-2026 11:00",
		"Profesional responsable",
	)
	if err == nil {
		t.Fatal("se permitio continuar despues de una identificacion negativa")
	}
}

// TestNoPermiteSaltarEtapas comprueba que no se puedan
// ejecutar operaciones antes de completar la etapa anterior.
func TestNoPermiteSaltarEtapas(t *testing.T) {

	codigoCaso := "TEST-FLUJO-003"

	err := RegistrarCaso(
		codigoCaso,
		"REFERENCIA-003",
		"08-12-2026",
		"HOSPITALARIO",
	)
	if err != nil {
		t.Fatalf("error al registrar el caso: %v", err)
	}

	err = RegistrarDocumento(codigoCaso, "ACTA", "FISCALIA")
	if err == nil {
		t.Fatal("se permitio registrar documentacion antes de autopsias")
	}

	err = ValidarDocumentacion(
		codigoCaso,
		"Funeraria de prueba",
		"Revision",
		"Responsable",
	)
	if err == nil {
		t.Fatal("se permitio validar documentacion antes de autopsias")
	}

	err = RegistrarTanatopraxia(
		codigoCaso,
		"Preparacion",
		"Responsable",
		"08-12-2026",
	)
	if err == nil {
		t.Fatal("se permitio tanatopraxia antes de documentacion")
	}

	err = RegistrarEntrega(
		codigoCaso,
		"Receptor",
		"Familiar",
		"08-12-2026",
	)
	if err == nil {
		t.Fatal("se permitio entregar un caso fuera de secuencia")
	}

	err = RegistrarIdentificacion(codigoCaso, "HUELLAS", "POSITIVO")
	if err != nil {
		t.Fatalf("error al registrar identificacion: %v", err)
	}

	err = RegistrarAutopsia(
		codigoCaso,
		"08-12-2026 12:00",
		"Profesional responsable",
	)
	if err != nil {
		t.Fatalf("error al registrar autopsia: %v", err)
	}

	err = RegistrarDocumento(codigoCaso, "ACTA", "FISCALIA")
	if err == nil {
		t.Fatal("se permitio documentacion antes de concluir autopsias")
	}

	err = ConcluirAutopsia(codigoCaso)
	if err != nil {
		t.Fatalf("error al concluir autopsia: %v", err)
	}

	err = ValidarDocumentacion(
		codigoCaso,
		"Funeraria de prueba",
		"Revision",
		"Responsable",
	)
	if err == nil {
		t.Fatal("se permitio validar un expediente sin documentos")
	}

	err = RegistrarDocumento(codigoCaso, "ACTA", "FISCALIA")
	if err != nil {
		t.Fatalf("error al registrar documento: %v", err)
	}

	err = ValidarDocumentacion(
		codigoCaso,
		"Funeraria de prueba",
		"Documentacion revisada",
		"Responsable",
	)
	if err != nil {
		t.Fatalf("error al validar documentacion: %v", err)
	}

	err = RegistrarTanatopraxia(
		codigoCaso,
		"Preparacion",
		"Responsable",
		"08-12-2026",
	)
	if err != nil {
		t.Fatalf("error al registrar tanatopraxia: %v", err)
	}

	err = RegistrarEntrega(
		codigoCaso,
		"Receptor",
		"Familiar",
		"08-12-2026",
	)
	if err == nil {
		t.Fatal("se permitio entrega antes de concluir tanatopraxia")
	}
}

// TestCasoInexistente comprueba que no se puedan realizar
// operaciones sobre un caso que no esta registrado.
func TestCasoInexistente(t *testing.T) {

	codigoCaso := "CASO-INEXISTENTE"

	operaciones := []struct {
		nombre string
		accion func() error
	}{
		{
			nombre: "identificacion",
			accion: func() error {
				return RegistrarIdentificacion(codigoCaso, "HUELLAS", "POSITIVO")
			},
		},
		{
			nombre: "autopsia",
			accion: func() error {
				return RegistrarAutopsia(codigoCaso, "08-12-2026 10:00", "Responsable")
			},
		},
		{
			nombre: "conclusion de autopsia",
			accion: func() error {
				return ConcluirAutopsia(codigoCaso)
			},
		},
		{
			nombre: "documentacion",
			accion: func() error {
				return RegistrarDocumento(codigoCaso, "ACTA", "FISCALIA")
			},
		},
		{
			nombre: "validacion documental",
			accion: func() error {
				return ValidarDocumentacion(codigoCaso, "Funeraria", "Revision", "Responsable")
			},
		},
		{
			nombre: "tanatopraxia",
			accion: func() error {
				return RegistrarTanatopraxia(codigoCaso, "Preparacion", "Responsable", "08-12-2026")
			},
		},
		{
			nombre: "conclusion de tanatopraxia",
			accion: func() error {
				return ConcluirTanatopraxia(codigoCaso)
			},
		},
		{
			nombre: "entrega",
			accion: func() error {
				return RegistrarEntrega(codigoCaso, "Receptor", "Familiar", "08-12-2026")
			},
		},
	}

	for _, operacion := range operaciones {
		t.Run(operacion.nombre, func(t *testing.T) {
			if err := operacion.accion(); err == nil {
				t.Errorf("se permitio una operacion sobre un caso inexistente")
			}
		})
	}
}
