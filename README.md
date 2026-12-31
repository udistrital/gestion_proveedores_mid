# gestion_proveedores_mid

API MID de gestión de proveedores del sistema Ágora. Orquesta el registro, la caracterización, la cuenta bancaria y la consulta de proveedores (personas naturales y jurídicas) sobre los CRUD de terceros, gestión de proveedores, parámetros y ubicaciones.

## Especificaciones Técnicas

### Tecnologías Implementadas y Versiones

- [Golang](https://github.com/udistrital/lineamientos_oas/blob/master/instalacion_de_herramientas/golang.md) 1.27
- [Beego](https://github.com/udistrital/lineamientos_oas/blob/master/instalacion_de_herramientas/beego.md) v2
- [UtilsOAS](https://github.com/udistrital/utils_oas) v2

### Variables de Entorno

Configurar antes de ejecutar (ver también `.env.example` y `conf/app.conf`).

```shell
# API
GESTION_PROVEEDORES_MID_HTTP_PORT=[puerto de la API]
GESTION_PROVEEDORES_MID_RUN_MODE=[dev|prod, por defecto prod]
CORS_ALLOWED_ORIGINS=[orígenes permitidos separados por coma, opcional]
PARAMETER_STORE=[ambiente en AWS Parameter Store, lo usa X-Ray; opcional en local]

# Servicios consumidos
TERCEROS_CRUD_SERVICE=[URL de terceros_crud, sin /v1]
GESTION_PROVEEDORES_CRUD_SERVICE=[URL de gestion_proveedores_crud, sin /v1]
PARAMETROS_CRUD_SERVICE=[URL de parametros_crud, sin /v1]
UBICACIONES_CRUD_SERVICE=[URL de ubicaciones_crud, con /v1]

# Ids de catálogo de terceros_crud
MID_TIPO_CONTRIBUYENTE_NATURAL=[Id de P_NATURAL]
MID_TIPO_CONTRIBUYENTE_JURIDICA=[Id de P_JURIDICA]
MID_TIPO_DOCUMENTO_NIT=[Id del tipo de documento NIT]
```

Si se omiten los Ids de catálogo, el MID los consulta en `terceros_crud` al arrancar y **no inicia** si la consulta falla.

Las siguientes variables son opcionales. Si se omiten, se usa el valor por defecto definido en `conf/app.conf`:

| Variable | Valor por defecto |
| -- | -- |
| `MID_TIPO_PROVEEDOR_NATURAL` | `1` |
| `MID_TIPO_PROVEEDOR_JURIDICO` | `2` |
| `MID_TIPO_PARAMETRO_CIIU` | `CIIU` |
| `MID_TIPO_PARAMETRO_CANAL_CONTACTO` | `MED_COMUNICACION` en cuenta bancaria; en caracterización solo se valida que el canal exista |
| `MID_TIPO_PARAMETRO_REGIMEN_CONTRIBUTIVO` | `REG_CONT` |
| `MID_TIPO_PARAMETRO_TIPO_CONFORMACION` | `TIPO_CONFORMACION` |
| `MID_GRUPO_PROCEDENCIA` | `PROCEDENCIA` |
| `MID_GRUPO_CARGO` | `Grupo_5` |
| `MID_GRUPO_PROVEEDOR_NATURAL` | `PROVEEDOR_NATURAL` |
| `MID_GRUPO_PROVEEDOR_JURIDICO` | `PROVEEDOR_JURIDICO` |
| `MID_TIPO_PARAMETRO_ENTIDAD_BANCARIA` | `EB` |
| `MID_TIPO_PARAMETRO_TIPO_CUENTA` | `TCB` |
| `MID_CODIGO_CANAL_CONTACTO_PAGO` | `EMAIL` |
| `MID_PROPOSITO_CONTACTO_PAGO` | `PAGOS` |

Las variables `MID_INFOCOMP_*` fijan el Id de un registro de `info_complementaria` cuando su código está duplicado. La lista completa está en `conf/app.conf`.

### Autenticación

Con `RUN_MODE` distinto de `dev`, las rutas `/v1/*` exigen el encabezado `Authorization` y responden `401` si falta o no es válido. El MID reenvía ese encabezado a los CRUD.

### Endpoints

Todas las rutas parten de `/v1/proveedores`. `GET /` responde el estado del servicio.

| Método | Ruta | Descripción |
| -- | -- | -- |
| POST | `/natural` | Registrar persona natural |
| PUT | `/natural/:terceroId` | Actualizar persona natural |
| POST | `/natural/caracterizacion` | Registrar caracterización de persona natural |
| PUT | `/natural/caracterizacion/:terceroId` | Actualizar caracterización por tercero |
| PUT | `/natural/caracterizacion/proveedor/:proveedorId` | Actualizar caracterización por proveedor |
| POST | `/juridica` | Registrar persona jurídica |
| PUT | `/juridica/:terceroId` | Actualizar persona jurídica |
| POST | `/juridica/caracterizacion` | Registrar caracterización de persona jurídica |
| PUT | `/juridica/caracterizacion/:terceroId` | Actualizar caracterización por tercero |
| PUT | `/juridica/caracterizacion/proveedor/:proveedorId` | Actualizar caracterización por proveedor |
| POST | `/cuenta-bancaria` | Registrar cuenta bancaria |
| PUT | `/cuenta-bancaria/:terceroId` | Actualizar cuenta bancaria |
| POST | `/consulta` | Consultar proveedor |

### Ejecución del Proyecto

#### Clonar el repositorio

```shell
git clone https://github.com/udistrital/gestion_proveedores_mid.git
cd gestion_proveedores_mid
```

#### Ejecución para Desarrollo

La API no lee el archivo `.env`: las variables se deben cargar en la terminal antes de ejecutarla.

```shell
cp .env.example .env # Configurar las variables de entorno
set -a; source .env; set +a # Cargar las variables en la terminal
go mod tidy
bee run
```

#### Ejecución con Docker

```shell
cp .env.example .env # Configurar las variables de entorno
GOOS=linux GOARCH=amd64 go build -o main
docker build -t gestion_proveedores_mid .
docker run --name gestion_proveedores_mid -p 8080:8080 --env-file .env gestion_proveedores_mid
```

Dentro del contenedor, `localhost` es el propio contenedor: las URL de los CRUD deben apuntar a un host accesible desde él.

#### Ejecución con docker-compose

No aplica: el repositorio no incluye `docker-compose.yml`.

### Ejecución Pruebas

Las pruebas usan servidores HTTP simulados y no requieren los CRUD ni variables de entorno.

```shell
go test ./...
```

## Estado CI

| Develop | Master |
| -- | -- |
| [![Build Status](https://hubci.portaloas.udistrital.edu.co/api/badges/udistrital/gestion_proveedores_mid/status.svg?ref=refs/heads/develop)](https://hubci.portaloas.udistrital.edu.co/udistrital/gestion_proveedores_mid) | [![Build Status](https://hubci.portaloas.udistrital.edu.co/api/badges/udistrital/gestion_proveedores_mid/status.svg?ref=refs/heads/master)](https://hubci.portaloas.udistrital.edu.co/udistrital/gestion_proveedores_mid) |

## Modelo de Datos

No aplica: el MID no tiene base de datos propia. Los datos pertenecen a los CRUD que consume:

- [terceros_crud](https://github.com/udistrital/terceros_crud)
- [gestion_proveedores_crud](https://github.com/udistrital/gestion_proveedores_crud)
- [parametros_crud](https://github.com/udistrital/parametros_crud)
- [ubicaciones_crud](https://github.com/udistrital/ubicaciones_crud)

## Licencia

This file is part of gestion_proveedores_mid.

gestion_proveedores_mid is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.

gestion_proveedores_mid is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.

You should have received a copy of the GNU General Public License along with gestion_proveedores_mid. If not, see [https://www.gnu.org/licenses/](https://www.gnu.org/licenses/).
