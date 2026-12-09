package tanatopraxia

import (
	"fmt"
	"strings"
)

// Tanatopraxia representa el procedimiento realizado a un cadaver.
type Tanatopraxia struct {
	codigoCaso    string
	procedimiento string
	responsable   string
	fecha         string
	estado        string
}

// tanatopraxias almacena los procedimientos registrados.
var tanatopraxias = make(map[string]*Tanatopraxia)

// RegistrarTanatopraxia registra el procedimiento realizado.
func RegistrarTanatopraxia(
	codigoCaso, procedimiento, responsable, fecha string,
) error {

	codigoCaso = strings.TrimSpace(codigoCaso)
	procedimiento = strings.TrimSpace(procedimiento)
	responsable = strings.TrimSpace(responsable)
	fecha = strings.TrimSpace(fecha)

	if codigoCaso == "" || procedimiento == "" ||
		responsable == "" || fecha == "" {
		return fmt.Errorf("todos los campos son obligatorios")
	}

	if _, existe := tanatopraxias[codigoCaso]; existe {
		return fmt.Errorf("el caso ya tiene un procedimiento registrado")
	}

	nuevoProcedimiento := &Tanatopraxia{
		codigoCaso:    codigoCaso,
		procedimiento: procedimiento,
		responsable:   responsable,
		fecha:         fecha,
		estado:        "REGISTRADA",
	}

	tanatopraxias[codigoCaso] = nuevoProcedimiento

	return nil
}

// ConsultarTanatopraxia permite consultar el procedimiento registrado.
func ConsultarTanatopraxia(codigoCaso string) (string, error) {

	codigoCaso = strings.TrimSpace(codigoCaso)

	procedimiento, existe := tanatopraxias[codigoCaso]
	if !existe {
		return "", fmt.Errorf("no se encontro el procedimiento")
	}

	return fmt.Sprintf(
		"Caso: %s\nProcedimiento: %s\nResponsable: %s\nFecha: %s\nEstado: %s",
		procedimiento.codigoCaso,
		procedimiento.procedimiento,
		procedimiento.responsable,
		procedimiento.fecha,
		procedimiento.estado,
	), nil
}

// ConcluirTanatopraxia registra la finalizacion del procedimiento.
func ConcluirTanatopraxia(codigoCaso string) error {

	codigoCaso = strings.TrimSpace(codigoCaso)

	procedimiento, existe := tanatopraxias[codigoCaso]
	if !existe {
		return fmt.Errorf("no se encontro el procedimiento")
	}

	if procedimiento.estado == "CONCLUIDA" {
		return fmt.Errorf("la tanatopraxia ya fue concluida")
	}

	procedimiento.estado = "CONCLUIDA"

	return nil
}

// ConsultarEstadoTanatopraxia permite consultar el estado del procedimiento.
func ConsultarEstadoTanatopraxia(codigoCaso string) (string, error) {

	codigoCaso = strings.TrimSpace(codigoCaso)

	procedimiento, existe := tanatopraxias[codigoCaso]
	if !existe {
		return "", fmt.Errorf("no se encontro el procedimiento")
	}

	return procedimiento.estado, nil
}
