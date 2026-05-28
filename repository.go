package main

import "time"

type Calculo struct {
	ID           int
	Tipo         string
	PrecioCompra float64
	Utilidad     float64
	CreatedAt    time.Time
}

func GuardarCalculo(tipo string, precioCompra float64, utilidad float64) error {
	_, err := DB.Exec(`
		INSERT INTO calculos (tipo, precio_compra, utilidad)
		VALUES ($1, $2, $3)
	`, tipo, precioCompra, utilidad)

	return err
}

func ObtenerCalculos() ([]Calculo, error) {
	rows, err := DB.Query(`
		SELECT id, tipo, precio_compra, utilidad, created_at
		FROM calculos
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []Calculo

	for rows.Next() {
		var c Calculo

		err := rows.Scan(
			&c.ID,
			&c.Tipo,
			&c.PrecioCompra,
			&c.Utilidad,
			&c.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		lista = append(lista, c)
	}

	return lista, nil
}
