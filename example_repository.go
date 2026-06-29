basePath: /api
definitions:
  models.Example:
    properties:
      created_at:
        type: string
      created_by:
        type: string
      deleted_at:
        type: string
      deleted_by:
        type: string
      exampleID:
        example: 80
        type: integer
      name:
        example: example
        type: string
      updated_at:
        type: string
      updated_by:
        type: string
    type: object
  models.ExampleCreateDTO:
    properties:
      name:
        example: example
        type: string
    type: object
  models.ExampleUpdateDTO:
    properties:
      exampleID:
        example: 80
        type: integer
      name:
        example: example
        type: string
    type: object
host: localhost:8080
info:
  contact: {}
  description: Microservicio template
  title: TEMPLATE Service
  version: "1.0"
paths:
  /examples/:
    get:
      description: Retorna la lista completa de ejemplos registrados
      produces:
      - application/json
      responses:
        "200":
          description: OK
          schema:
            items:
              $ref: '#/definitions/models.Example'
            type: array
        "500":
          description: Internal Server Error
          schema:
            additionalProperties:
              type: string
            type: object
      security:
      - BearerAuth: []
      summary: Obtener todos los ejemplos
      tags:
      - examples
    post:
      consumes:
      - application/json
      description: Registra un nuevo ejemplo en el sistema
      parameters:
      - description: Datos del nuevo ejemplo
        in: body
        name: example
        required: true
        schema:
          $ref: '#/definitions/models.ExampleCreateDTO'
      produces:
      - application/json
      responses:
        "201":
          description: Created
          schema:
            type: string
        "400":
          description: Bad Request
          schema:
            additionalProperties:
              type: string
            type: object
        "401":
          description: Unauthorized
          schema:
            additionalProperties:
              type: string
            type: object
        "500":
          description: Internal Server Error
          schema:
            additionalProperties:
              type: string
            type: object
      security:
      - BearerAuth: []
      summary: Crear servicio
      tags:
      - examples
    put:
      consumes:
      - application/json
      description: Actualiza los datos de un ejemplo existente
      parameters:
      - description: Datos del ejemplo a actualizar
        in: body
        name: example
        required: true
        schema:
          $ref: '#/definitions/models.ExampleUpdateDTO'
      produces:
      - application/json
      responses:
        "200":
          description: OK
          schema:
            type: string
        "400":
          description: Bad Request
          schema:
            additionalProperties:
              type: string
            type: object
        "401":
          description: Unauthorized
          schema:
            additionalProperties:
              type: string
            type: object
        "500":
          description: Internal Server Error
          schema:
            additionalProperties:
              type: string
            type: object
      security:
      - BearerAuth: []
      summary: Actualizar ejemplo
      tags:
      - examples
  /examples/{id}:
    delete:
      description: Elimina (soft delete) un ejemplo a partir de su ID
      parameters:
      - description: ID del ejemplo
        in: path
        name: id
        required: true
        type: integer
      produces:
      - application/json
      responses:
        "200":
          description: OK
          schema:
            type: string
        "400":
          description: Bad Request
          schema:
            additionalProperties:
              type: string
            type: object
        "401":
          description: Unauthorized
          schema:
            additionalProperties:
              type: string
            type: object
        "500":
          description: Internal Server Error
          schema:
            additionalProperties:
              type: string
            type: object
      security:
      - BearerAuth: []
      summary: Eliminar ejemplo por ID
      tags:
      - examples
    get:
      description: Retorna un ejemplo específico por su ID numérico
      parameters:
      - description: ID del ejemplo
        in: path
        name: id
        required: true
        type: integer
      produces:
      - application/json
      responses:
        "200":
          description: OK
          schema:
            $ref: '#/definitions/models.Example'
        "400":
          description: Bad Request
          schema:
            additionalProperties:
              type: string
            type: object
        "404":
          description: Not Found
          schema:
            additionalProperties:
              type: string
            type: object
      security:
      - BearerAuth: []
      summary: Obtener ejemplo por ID
      tags:
      - examples
securityDefinitions:
  BearerTEMPLATE:
    description: 'Token JWT con el formato: Bearer {token}'
    in: header
    name: Authorization
    type: apiKey
swagger: "2.0"
