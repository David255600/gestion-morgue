package flujo

import (
	"fmt"
	"strings"

	"github.com/David255600/gestion-morgue/autopsias"
	"github.com/David255600/gestion-morgue/documentacion"
	"github.com/David255600/gestion-morgue/entrega"
	"github.com/David255600/gestion-morgue/ingreso"
	"github.com/David255600/gestion-morgue/necroidentificacion"
	"github.com/David255600/gestion-morgue/tanatopraxia"
)

// estadosFlujo almacena la etapa actual de cada caso.
var estadosFlujo = make(map[string]string)

// RegistrarCaso inicia el proceso de un nuevo caso.
func RegistrarCaso(
	codigoCaso,
	referenciaIdentificacion,
	fechaIngreso,
	procedencia string,
) error {

	codigoCaso = strings.TrimSpace(codigoCaso)

	if codigoCaso == "" {
		return fmt.Errorf("el codigo del caso es obligatorio")
	}

	if _, existe := estadosFlujo[codigoCaso]; existe {
		return fmt.Errorf("el caso ya existe en el flujo")
	}

	err := ingreso.RegistrarIngreso(
		codigoCaso,
		referenciaIdentificacion,
		fechaIngreso,
		procedencia,
	)
	if err != nil {
		return err
	}

	estadosFlujo[codigoCaso] = "INGRESADO"

	return nil
}

// RegistrarIdentificacion registra el resultado de necroidentificacion.
func RegistrarIdentificacion(
	codigoCaso,
	metodo,
	resultado string,
) error {

	codigoCaso = strings.TrimSpace(codigoCaso)
	resultado = strings.TrimSpace(resultado)

	estado, existe := estadosFlujo[codigoCaso]
	if !existe {
		return fmt.Errorf("el caso no existe en el flujo")
	}

	if estado != "INGRESADO" {
		return fmt.Errorf("el caso no se encuentra habilitado para identificacion")
	}

	consultor := ingreso.ServicioConsulta{}

	err := necroidentificacion.RegistrarProcesoIdentificacion(
		consultor,
		codigoCaso,
		metodo,
		resultado,
	)
	if err != nil {
		return err
	}

	if resultado == "NEGATIVO" {
		estadosFlujo[codigoCaso] = "DETENIDO_IDENTIFICACION"
		return nil
	}

	err = ingreso.ActualizarEstadoIngreso(
		codigoCaso,
		"EN_NECROIDENTIFICACION",
	)
	if err != nil {
		return err
	}

	estadosFlujo[codigoCaso] = "EN_NECROIDENTIFICACION"

	return nil
}

// ConsultarEstadoFlujo permite conocer la etapa actual de un caso.
func ConsultarEstadoFlujo(codigoCaso string) (string, error) {

	codigoCaso = strings.TrimSpace(codigoCaso)

	estado, existe := estadosFlujo[codigoCaso]
	if !existe {
		return "", fmt.Errorf("el caso no existe en el flujo")
	}

	return estado, nil
}

// RegistrarAutopsia programa una autopsia cuando la identificacion es positiva.
func RegistrarAutopsia(
	codigoCaso, fechaHora, profesionalResponsable string,
) error {

	codigoCaso = strings.TrimSpace(codigoCaso)

	estado, existe := estadosFlujo[codigoCaso]
	if !existe {
		return fmt.Errorf("el caso no existe en el flujo")
	}

	if estado != "EN_NECROIDENTIFICACION" {
		return fmt.Errorf("el caso no esta habilitado para autopsia")
	}

	resultado, err := necroidentificacion.ConsultarIdentificacion(codigoCaso)
	if err != nil {
		return err
	}

	if !strings.HasSuffix(resultado, " - POSITIVO") {
		return fmt.Errorf("la identificacion no tiene resultado positivo")
	}

	err = autopsias.AgendarAutopsia(
		codigoCaso,
		fechaHora,
		profesionalResponsable,
	)
	if err != nil {
		return err
	}

	err = ingreso.ActualizarEstadoIngreso(
		codigoCaso,
		"EN_AUTOPSIAS",
	)
	if err != nil {
		return err
	}

	estadosFlujo[codigoCaso] = "EN_AUTOPSIAS"

	return nil
}

// ConcluirAutopsia finaliza la autopsia y habilita Documentacion.
func ConcluirAutopsia(codigoCaso string) error {

	codigoCaso = strings.TrimSpace(codigoCaso)

	estado, existe := estadosFlujo[codigoCaso]
	if !existe {
		return fmt.Errorf("el caso no existe en el flujo")
	}

	if estado != "EN_AUTOPSIAS" {
		return fmt.Errorf("el caso no se encuentra en la etapa de autopsias")
	}

	err := autopsias.ConcluirAutopsia(codigoCaso)
	if err != nil {
		return err
	}

	err = ingreso.ActualizarEstadoIngreso(
		codigoCaso,
		"EN_DOCUMENTACION",
	)
	if err != nil {
		return err
	}

	estadosFlujo[codigoCaso] = "EN_DOCUMENTACION"

	return nil
}

// RegistrarDocumento agrega documentos al expediente.
func RegistrarDocumento(
	codigoCaso, tipoDocumento, entidadEmisora string,
) error {

	codigoCaso = strings.TrimSpace(codigoCaso)

	estado, existe := estadosFlujo[codigoCaso]
	if !existe {
		return fmt.Errorf("el caso no existe en el flujo")
	}

	if estado != "EN_DOCUMENTACION" {
		return fmt.Errorf("el caso no esta habilitado para documentacion")
	}

	return documentacion.RegistrarDocumento(
		codigoCaso,
		tipoDocumento,
		entidadEmisora,
	)
}

// ValidarDocumentacion valida el expediente y habilita Tanatopraxia.
func ValidarDocumentacion(
	codigoCaso, funeraria, observacion, responsable string,
) error {

	codigoCaso = strings.TrimSpace(codigoCaso)

	estado, existe := estadosFlujo[codigoCaso]
	if !existe {
		return fmt.Errorf("el caso no existe en el flujo")
	}

	if estado != "EN_DOCUMENTACION" {
		return fmt.Errorf("el caso no se encuentra en la etapa de documentacion")
	}

	_, err := documentacion.VerificarDocumentacion(
		codigoCaso,
		funeraria,
	)
	if err != nil {
		return err
	}

	err = documentacion.RegistrarValidacionDocumental(
		codigoCaso,
		observacion,
		responsable,
	)
	if err != nil {
		return err
	}

	err = ingreso.ActualizarEstadoIngreso(
		codigoCaso,
		"EN_TANATOPRAXIA",
	)
	if err != nil {
		return err
	}

	estadosFlujo[codigoCaso] = "EN_TANATOPRAXIA"

	return nil
}

// RegistrarTanatopraxia registra el procedimiento realizado.
func RegistrarTanatopraxia(
	codigoCaso, procedimiento, responsable, fecha string,
) error {

	codigoCaso = strings.TrimSpace(codigoCaso)

	estado, existe := estadosFlujo[codigoCaso]
	if !existe {
		return fmt.Errorf("el caso no existe en el flujo")
	}

	if estado != "EN_TANATOPRAXIA" {
		return fmt.Errorf("el caso no esta habilitado para tanatopraxia")
	}

	return tanatopraxia.RegistrarTanatopraxia(
		codigoCaso,
		procedimiento,
		responsable,
		fecha,
	)
}

// ConcluirTanatopraxia finaliza el procedimiento y habilita Entrega.
func ConcluirTanatopraxia(codigoCaso string) error {

	codigoCaso = strings.TrimSpace(codigoCaso)

	estado, existe := estadosFlujo[codigoCaso]
	if !existe {
		return fmt.Errorf("el caso no existe en el flujo")
	}

	if estado != "EN_TANATOPRAXIA" {
		return fmt.Errorf("el caso no se encuentra en la etapa de tanatopraxia")
	}

	err := tanatopraxia.ConcluirTanatopraxia(codigoCaso)
	if err != nil {
		return err
	}

	err = ingreso.ActualizarEstadoIngreso(
		codigoCaso,
		"EN_ENTREGA",
	)
	if err != nil {
		return err
	}

	estadosFlujo[codigoCaso] = "EN_ENTREGA"

	return nil
}

// RegistrarEntrega registra la entrega y cierra el caso.
func RegistrarEntrega(
	codigoCaso, nombreReceptor, parentesco, fechaEntrega string,
) error {

	// Normalizar los datos recibidos.
	codigoCaso = strings.TrimSpace(codigoCaso)
	nombreReceptor = strings.TrimSpace(nombreReceptor)
	parentesco = strings.TrimSpace(parentesco)
	fechaEntrega = strings.TrimSpace(fechaEntrega)

	// Verificar que el caso exista.
	estado, existe := estadosFlujo[codigoCaso]
	if !existe {
		return fmt.Errorf("el caso no existe en el flujo")
	}

	// Comprobar que el caso se encuentre en la etapa de entrega.
	if estado != "EN_ENTREGA" {
		return fmt.Errorf("el caso no esta habilitado para entrega")
	}

	// Validar los datos antes de modificar la habilitacion.
	if nombreReceptor == "" {
		return fmt.Errorf("el nombre del receptor es obligatorio")
	}

	if parentesco == "" {
		return fmt.Errorf("el parentesco del receptor es obligatorio")
	}

	if fechaEntrega == "" {
		return fmt.Errorf("la fecha de entrega es obligatoria")
	}

	// Comprobar que la tanatopraxia haya concluido.
	estadoTanatopraxia, err := tanatopraxia.ConsultarEstadoTanatopraxia(codigoCaso)
	if err != nil {
		return err
	}

	if estadoTanatopraxia != "CONCLUIDA" {
		return fmt.Errorf("la tanatopraxia no ha sido concluida")
	}

	// Habilitar la entrega solamente cuando los datos son validos.
	err = entrega.HabilitarEntrega(codigoCaso)
	if err != nil {
		return err
	}

	// Verificar que se cumplan los requisitos de entrega.
	puedeEntregarse, err := entrega.VerificarRequisitosEntrega(codigoCaso)
	if err != nil {
		return err
	}

	if !puedeEntregarse {
		return fmt.Errorf("el caso no cumple los requisitos para la entrega")
	}

	// Registrar los datos de la entrega.
	err = entrega.RegistrarEntrega(
		codigoCaso,
		nombreReceptor,
		parentesco,
		fechaEntrega,
	)
	if err != nil {
		return err
	}

	// Actualizar el estado general del ingreso.
	err = ingreso.ActualizarEstadoIngreso(
		codigoCaso,
		"ENTREGADO",
	)
	if err != nil {
		return err
	}

	// Cerrar definitivamente el flujo del caso.
	estadosFlujo[codigoCaso] = "ENTREGADO"

	return nil
}
