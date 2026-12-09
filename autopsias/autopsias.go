package autopsias

import (
	"fmt"
	"strings"
)

// Autopsia representa una autopsia programada para un caso.
type Autopsia struct {
	codigoCaso             string
	fechaHora              string
	profesionalResponsable string
	estado                 string
}

// autopsias almacena las autopsias mediante el codigo del caso.
var autopsias = make(map[string]*Autopsia)

// AgendarAutopsia registra una autopsia en la agenda.
func AgendarAutopsia(codigoCaso, fechaHora, profesionalResponsable string) error {

	codigoCaso = strings.TrimSpace(codigoCaso)
	fechaHora = strings.TrimSpace(fechaHora)
	profesionalResponsable = strings.TrimSpace(profesionalResponsable)

	if codigoCaso == "" || fechaHora == "" || profesionalResponsable == "" {
		return fmt.Errorf("todos los campos son obligatorios")
	}

	if _, existe := autopsias[codigoCaso]; existe {
		return fmt.Errorf("el caso ya tiene una autopsia registrada")
	}

	nuevaAutopsia := &Autopsia{
		codigoCaso:             codigoCaso,
		fechaHora:              fechaHora,
		profesionalResponsable: profesionalResponsable,
		estado:                 "PROGRAMADA",
	}

	autopsias[codigoCaso] = nuevaAutopsia

	return nil
}

// ReprogramarAutopsia permite modificar la fecha de una autopsia.
func ReprogramarAutopsia(codigoCaso, nuevaFechaHora, profesionalResponsable string) error {

	codigoCaso = strings.TrimSpace(codigoCaso)
	nuevaFechaHora = strings.TrimSpace(nuevaFechaHora)
	profesionalResponsable = strings.TrimSpace(profesionalResponsable)

	if codigoCaso == "" || nuevaFechaHora == "" || profesionalResponsable == "" {
		return fmt.Errorf("todos los campos son obligatorios")
	}

	autopsia, existe := autopsias[codigoCaso]
	if !existe {
		return fmt.Errorf("no se encontro la autopsia")
	}

	if autopsia.estado != "PROGRAMADA" {
		return fmt.Errorf("no se puede reprogramar una autopsia concluida")
	}

	autopsia.fechaHora = nuevaFechaHora
	autopsia.profesionalResponsable = profesionalResponsable

	return nil
}

// ConsultarAgenda consulta las autopsias programadas para una fecha.
func ConsultarAgenda(fecha string) ([]string, error) {

	fecha = strings.TrimSpace(fecha)

	if fecha == "" {
		return nil, fmt.Errorf("la fecha es obligatoria")
	}

	var resultados []string

	for _, autopsia := range autopsias {
		if strings.Contains(autopsia.fechaHora, fecha) {
			resultado := fmt.Sprintf(
				"Caso: %s | Fecha: %s | Responsable: %s | Estado: %s",
				autopsia.codigoCaso,
				autopsia.fechaHora,
				autopsia.profesionalResponsable,
				autopsia.estado,
			)

			resultados = append(resultados, resultado)
		}
	}

	return resultados, nil
}

// ConcluirAutopsia registra la finalizacion de una autopsia.
func ConcluirAutopsia(codigoCaso string) error {

	codigoCaso = strings.TrimSpace(codigoCaso)

	autopsia, existe := autopsias[codigoCaso]
	if !existe {
		return fmt.Errorf("no se encontro la autopsia")
	}

	if autopsia.estado != "PROGRAMADA" {
		return fmt.Errorf("la autopsia ya fue concluida")
	}

	autopsia.estado = "CONCLUIDA"

	return nil
}

// ConsultarEstadoAutopsia permite consultar el estado de una autopsia.
func ConsultarEstadoAutopsia(codigoCaso string) (string, error) {

	codigoCaso = strings.TrimSpace(codigoCaso)

	autopsia, existe := autopsias[codigoCaso]
	if !existe {
		return "", fmt.Errorf("no se encontro la autopsia")
	}

	return autopsia.estado, nil
}
