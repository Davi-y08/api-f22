# Deploy da API no Render

Crie um Web Service no Render apontando para esta pasta:

- Root Directory: `api`
- Runtime: `Go`
- Build Command: `go build -tags netgo -ldflags '-s -w' -o app ./cmd/api`
- Start Command: `./app`

Variaveis de ambiente:

```env
DATABASE_URL=postgres://usuario:senha@host:5432/database
JWT_SECRET_KEY=uma-chave-grande-e-secreta
CORS_ALLOWED_ORIGINS=https://seu-front.vercel.app
COOKIE_SECURE=true
COOKIE_SAMESITE=none
```

O Render injeta a variavel `PORT`; a API ja usa essa porta automaticamente.
