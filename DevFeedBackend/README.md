# Dev Feed Backend

Backend para o projeto Dev Feed: autenticação JWT com refresh token, feed público de posts e CRUD protegido.

Execução local com `dotnet run` ou em container via **Kiri** (seção [Run with Kiri (Docker)](#run-with-kiri-docker) abaixo).

## Libraries

```
dotnet add package Microsoft.EntityFrameworkCore.Sqlite --version 10.0.0
dotnet add package Microsoft.EntityFrameworkCore.Design --version 10.0.0
dotnet add package Microsoft.AspNetCore.Authentication.JwtBearer --version 10.0.0
dotnet add package Microsoft.IdentityModel.Tokens --version 8.7.0
dotnet add package System.IdentityModel.Tokens.Jwt --version 8.7.0
dotnet add package BCrypt.Net-Next --version 4.0.3
dotnet add package Scalar.AspNetCore --version 2.*
```

## Migrations

```
dotnet tool install --global dotnet-ef --version 10.*
or
dotnet tool update --global dotnet-ef --version 10.*
dotnet ef database update
```

A migration `InitialCreate` já está versionada em `Migrations/`. Em um clone novo, use normalmente `dotnet ef database update` (ou apenas `dotnet run`, que aplica migrations na subida).

Só execute `dotnet ef migrations add <Nome>` após alterar entidades ou o `DbContext`.

## Run Project

```
dotnet build
dotnet run
```

## Integration tests (E2E)

Testes de integração da API (xUnit + `WebApplicationFactory`, SQLite temporário):

```
cd DevFeedBackend.IntegrationTests
dotnet test --configuration Release
```

No monorepo `flutter-apps`: `./flutter-backend-e2e.sh test dev-feed` (só .NET) ou `./flutter-backend-e2e.sh smoke dev-feed` (container + HTTP).

## Run with Kiri (Docker)

Com o [Kiri](https://kiri.dev) ativo (no Linux: `sudo kiri daemon` ou app aberto), na pasta deste backend:

```
kiri compose build
kiri compose up -d
```

Ou a partir da raiz do monorepo `flutter-apps`: `./flutter-backend-kiri.sh up dev-feed`.

O SQLite persiste no volume Docker; ambiente `Development` (Scalar/OpenAPI habilitados). Portas no host permanecem as mesmas abaixo.

Para encerrar: `kiri compose down` ou `./flutter-backend-kiri.sh down dev-feed`.

Opcional: `Jwt__Key` e demais chaves podem ser sobrescritas via `environment` no `compose.yaml`.

## Accessing

API: http://localhost:5209/api/v1 · OpenAPI: http://localhost:5209/openapi/v1.json · Scalar: http://localhost:5209/scalar

## Examples of commits

```
git add . && git commit -m ":rocket: Initial commit." && git push
git add . && git commit -m ":building_construction: Added initial project architecture." && git push
git add . && git commit -m ":building_construction: Update project architecture." && git push
git add . && git commit -m ":memo: Updated project documentation." && git push
git add . && git commit -m ":memo: Updated code documentation." && git push
git add . && git commit -m ":white_check_mark: Added feature xyz." && git push
git add . && git commit -m ":wrench: Fixed xyz usage." && git push
git add . && git commit -m ":heavy_minus_sign: Removed xyz." && git push
git add . && git commit -m ":memo: Adjusted project imports." && git push
git add . && git commit -m ":arrow_up: Updated dependencies." && git push
git add . && git commit -m ":arrow_down: Removed dependencies." && git push
git add . && git commit -m ":wastebasket: Removed unused code." && git push
```

## License

[MIT License](https://opensource.org/licenses/MIT)

Copyright (c) 2026 William Franco.
