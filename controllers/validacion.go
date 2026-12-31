package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// validarObligatorios comprueba que el cuerpo JSON incluya cada campo indicado (columnas
// NOT NULL que no son llave foránea) con un valor: el campo no puede faltar, ser null ni,
// si es texto, estar vacío o tener solo espacios. Sin esta validación, json.Unmarshal deja
// el valor cero de Go ("", 0, false o fecha cero) y la base de datos lo acepta.
// Los valores 0 y false enviados explícitamente son válidos.
func validarObligatorios(cuerpo []byte, campos ...string) error {
	var recibido map[string]json.RawMessage
	if err := json.Unmarshal(cuerpo, &recibido); err != nil {
		return err
	}
	for _, campo := range campos {
		valor, ok := buscarCampo(recibido, campo)
		if !ok || bytes.Equal(bytes.TrimSpace(valor), []byte("null")) {
			return fmt.Errorf("the field %s is required and cannot be null", campo)
		}
		var texto string
		if json.Unmarshal(valor, &texto) == nil && strings.TrimSpace(texto) == "" {
			return fmt.Errorf("the field %s cannot be empty", campo)
		}
	}
	return nil
}

// buscarCampo retorna el valor del campo en el cuerpo. Como json.Unmarshal, prefiere la
// coincidencia exacta y, si no existe, acepta el nombre sin distinguir mayúsculas.
func buscarCampo(recibido map[string]json.RawMessage, campo string) (json.RawMessage, bool) {
	if valor, ok := recibido[campo]; ok {
		return valor, true
	}
	for clave, valor := range recibido {
		if strings.EqualFold(clave, campo) {
			return valor, true
		}
	}
	return nil, false
}

// validarRelacionInmutable impide modificar una relación existente mediante PUT.
// Si el campo se omite, se conserva el valor almacenado.
// Si se envía, su Id debe coincidir con el Id original.
func validarRelacionInmutable(cuerpo []byte, campo string, idAlmacenado *int) error {
	var recibido map[string]json.RawMessage
	if err := json.Unmarshal(cuerpo, &recibido); err != nil {
		return err
	}

	valor, existe := buscarCampo(recibido, campo)
	if !existe {
		return nil
	}

	valor = bytes.TrimSpace(valor)
	if bytes.Equal(valor, []byte("null")) {
		if idAlmacenado == nil {
			return nil
		}
		return fmt.Errorf("the relationship %s cannot be modified", campo)
	}

	var relacion struct {
		Id *int
	}
	if err := json.Unmarshal(valor, &relacion); err != nil {
		return fmt.Errorf("invalid relationship %s", campo)
	}

	if idAlmacenado == nil || relacion.Id == nil || *relacion.Id != *idAlmacenado {
		return fmt.Errorf("the relationship %s cannot be modified", campo)
	}

	return nil
}

// validarRelacionRequerida comprueba que una relación esté presente en el JSON,
// no sea null y contenga un Id entero mayor que cero.
func validarRelacionRequerida(cuerpo []byte, campo string) error {
	var recibido map[string]json.RawMessage
	if err := json.Unmarshal(cuerpo, &recibido); err != nil {
		return err
	}

	valor, existe := buscarCampo(recibido, campo)
	if !existe || bytes.Equal(bytes.TrimSpace(valor), []byte("null")) {
		return fmt.Errorf("the relationship %s is required", campo)
	}

	var relacion struct {
		Id *int
	}
	if err := json.Unmarshal(valor, &relacion); err != nil {
		return fmt.Errorf("invalid relationship %s", campo)
	}

	if relacion.Id == nil || *relacion.Id <= 0 {
		return fmt.Errorf("the relationship %s must contain a valid Id", campo)
	}

	return nil
}
