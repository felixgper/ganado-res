# Plataforma Ganado de Res

Aplicacion web en Go para controlar:

- compra de res viva o res muerta
- subtipos `engorde` y `viajero`
- entrada y salida del peso como equivalente en dinero
- cortes comerciales, menudencias, sangre, huesos, cuero, sebo y merma
- utilidad proyectada por operacion
- exportacion compatible con Excel

## Ejecutar

Usa una instalacion local de Go y levanta el servidor:

```bash
/ruta/a/go/bin/go run .
```

Luego abre `http://localhost:8080`.

## Ajustes del negocio

La logica principal esta en [main.go](/home/felix/Escritorio/plataforma-ganado-res/main.go):

- `profiles`: porcentajes por tipo de res y subtipo
- `cutDefs`: distribucion de cortes
- `SuggestedBuyPrice`: precio sugerido por kg
- `Factor`: valorizacion relativa por componente o corte

Los porcentajes son referenciales. Sirven como base para afinar tu operacion real en Peru.
