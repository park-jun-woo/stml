//ff:type feature=react type=model
//ff:what sampleOpenAPIDoc — 시험 사이트 OpenAPI 문서(sampleOps와 같은 op들)
package react

// sampleOpenAPIDoc is the OpenAPI document of the sample site.
var sampleOpenAPIDoc = `openapi: 3.0.3
info:
  title: sample
  version: 1.0.0
security:
  - bearer: []
paths:
  /api/login:
    post:
      operationId: Login
      security: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [email, password]
              properties:
                email: { type: string }
                password: { type: string }
      responses:
        "200":
          description: tokens
          content:
            application/json:
              schema: { $ref: "#/components/schemas/Tokens" }
  /api/refresh:
    post:
      operationId: Refresh
      security: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [refresh_token]
              properties:
                refresh_token: { type: string }
      responses:
        "200":
          description: tokens
          content:
            application/json:
              schema: { $ref: "#/components/schemas/Tokens" }
  /api/logout:
    post:
      operationId: Logout
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [refresh_token]
              properties:
                refresh_token: { type: string }
      responses:
        "204":
          description: signed out
  /api/me:
    get:
      operationId: GetMe
      responses:
        "200":
          description: me
          content:
            application/json:
              schema: { $ref: "#/components/schemas/User" }
  /api/posts:
    get:
      operationId: ListPosts
      parameters:
        - { name: q, in: query, schema: { type: string } }
        - { name: limit, in: query, schema: { type: integer } }
        - { name: page, in: query, schema: { type: integer } }
        - { name: draft, in: query, schema: { type: boolean } }
      responses:
        "200":
          description: posts
          content:
            application/json:
              schema:
                type: object
                required: [items]
                properties:
                  items:
                    type: array
                    items: { $ref: "#/components/schemas/Post" }
    post:
      operationId: CreatePost
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [title, body]
              properties:
                title: { type: string }
                body: { type: string }
      responses:
        "201":
          description: created
          content:
            application/json:
              schema:
                type: object
                required: [id]
                properties:
                  id: { type: string }
  /api/posts/{id}:
    get:
      operationId: GetPost
      parameters:
        - { name: id, in: path, required: true, schema: { type: integer } }
      responses:
        "200":
          description: post
          content:
            application/json:
              schema: { $ref: "#/components/schemas/Post" }
    delete:
      operationId: DeletePost
      parameters:
        - { name: id, in: path, required: true, schema: { type: integer } }
        - { name: reason, in: query, schema: { type: string } }
      responses:
        "204":
          description: deleted
  /api/sessions/revoke:
    post:
      operationId: RevokeSessions
      responses:
        "204":
          description: revoked
  /api/users/{id}/posts:
    get:
      operationId: ListUserPosts
      parameters:
        - { name: id, in: path, required: true, schema: { type: string } }
      responses:
        "200":
          description: posts
          content:
            application/json:
              schema:
                type: object
                required: [items]
                properties:
                  items:
                    type: array
                    items: { $ref: "#/components/schemas/Post" }
components:
  securitySchemes:
    bearer: { type: http, scheme: bearer }
  schemas:
    Tokens:
      type: object
      required: [access_token, refresh_token]
      properties:
        access_token: { type: string }
        refresh_token: { type: string }
    User:
      type: object
      required: [id, name]
      properties:
        id: { type: string }
        name: { type: string }
    Post:
      type: object
      required: [id, title, body]
      properties:
        id: { type: string }
        title: { type: string }
        body: { type: string }
`
