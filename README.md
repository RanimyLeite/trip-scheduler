# Trip Scheduler API

API REST em Go para sincronizar viagens externas, alocar motoristas e veículos, cancelar viagens e exportar a escala do dia em arquivo TXT.

O projeto usa Go, PostgreSQL e Docker. As regras que não podem falhar sob concorrência ficam protegidas no banco, não só na aplicação.

## Tecnologias

- Go 1.26.5
- Chi, para o roteamento HTTP
- PostgreSQL 15
- pgx, como driver e pool de conexões
- Goose, para as migrations
- Docker e Docker Compose
- O pacote `testing` da biblioteca padrão, para testes unitários e de integração

## Funcionalidades

- Sincronização de viagens em lote, com até 500 itens
- Idempotência pelo `external_id`
- Descarte de atualizações com `updated_at` anterior ou igual ao registro já salvo
- Uma viagem cancelada localmente permanece cancelada, mesmo que a sincronização traga uma versão mais nova com status `scheduled`
- Conversão da partida pelo fuso do terminal de origem e da chegada pelo fuso do terminal de destino
- Alocação de motorista e veículo da mesma garagem da viagem
- Troca da alocação anterior na mesma transação
- Recusa de sobreposição de motorista ou veículo pela constraint de exclusão do PostgreSQL
- Descanso mínimo do motorista, configurável e com padrão de 8 horas
- Recálculo dos períodos de uma alocação existente quando o horário da viagem muda; se o novo horário conflitar, a atualização inteira é desfeita
- Cancelamento que preserva a viagem e remove a alocação na mesma transação
- Escala diária pela data local de partida
- Exportação TXT com registros de 80 bytes

## Pré-requisitos

- Go 1.26 ou superior
- Docker e Docker Compose
- Git
- [Goose](https://github.com/pressly/goose) instalado na máquina, para aplicar as migrations

## Instalação

```bash
git clone https://github.com/RanimyLeite/trip-scheduler.git
cd trip-scheduler
go mod download
```

O código entregue está na branch `development`.

## Configuração

```bash
cp .env.example .env
```

```bash
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_NAME=trip_scheduler
DB_USER=postgres
DB_PASSWORD=postgres

DB_MAX_CONNS=10
DB_MIN_CONNS=2
DB_MAX_CONN_LIFETIME=1h
DB_MAX_CONN_IDLE_TIME=30m
DB_HEALTH_TIMEOUT=3s

DRIVER_MIN_REST=8h

DATABASE_URL=postgres://postgres:postgres@localhost:5432/trip_scheduler?sslmode=disable
TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/trip_scheduler_test?sslmode=disable
```

- `APP_PORT` é a porta HTTP. O padrão é `8080`.
- `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER` e `DB_PASSWORD` formam a conexão usada pela API. A senha não tem valor padrão.
- `DB_MAX_CONNS` e `DB_MIN_CONNS` limitam o pool. O mínimo não pode ser maior que o máximo.
- `DB_MAX_CONN_LIFETIME` e `DB_MAX_CONN_IDLE_TIME` limitam a vida e o tempo ocioso de cada conexão.
- `DB_HEALTH_TIMEOUT` é o tempo máximo da consulta de readiness. O padrão é `3s`.
- `DRIVER_MIN_REST` é o descanso mínimo entre viagens do mesmo motorista. O padrão é `8h`.
- `DATABASE_URL` é usada pelo Goose, a partir do host. A API não lê essa variável.
- `TEST_DATABASE_URL` é usada somente pelos testes de integração.

Dentro do Compose, a API recebe `DB_HOST=postgres`. No host, o valor continua `localhost`.

O arquivo `.env` fica fora do Git.

## Execução com Docker

O Compose sobe o PostgreSQL e a API. A API só inicia depois que o banco responde ao healthcheck. As migrations não rodam sozinhas.

```bash
docker compose up -d --build
docker compose ps
docker compose logs -f
```

Com o Postgres no ar, carregue o `.env` e aplique as migrations a partir do host:

```bash
set -a
source .env
set +a

goose -dir migrations postgres "$DATABASE_URL" up
```

Para parar os containers:

```bash
docker compose down
```

`docker compose down -v` também apaga o volume do PostgreSQL.

## Migrations

```bash
goose -dir migrations postgres "$DATABASE_URL" up
goose -dir migrations postgres "$DATABASE_URL" status
goose -dir migrations postgres "$DATABASE_URL" down
```

`00001_create_tables.sql` cria garagens, motoristas, veículos, terminais, viagens e alocações. `00002_seed_data.sql` insere os dados iniciais:

| Tipo | Registros |
|---|---|
| Terminais | BSB, GYN, FOR, CBA, PVH e MAO |
| Garagens | `GAR001` Garagem Central e `GAR002` Garagem Regional |
| Motoristas | `00000001` a `00000003` na Garagem Central; `00000004` e `00000005` na Garagem Regional |
| Veículos | `BUS001` a `BUS003` na Garagem Central; `BUS004` e `BUS005` na Garagem Regional |

## Execução local

Com o Postgres acessível em `localhost:5432` e as migrations aplicadas:

```bash
go run ./cmd/api
```

```bash
curl http://localhost:8080/health
curl http://localhost:8080/health/ready
```

## Endpoints

### Health check

`GET /health` informa se o processo está no ar.

### Readiness

`GET /health/ready` consulta o PostgreSQL dentro de `DB_HEALTH_TIMEOUT`. A resposta é `200` quando o banco responde e `503` quando não responde.

### Sincronização de viagens

`POST /sync/trips`

```bash
curl -X POST http://localhost:8080/sync/trips \
  -H "Content-Type: application/json" \
  -d '{
    "trips": [
      {
        "external_id": "TRIP00000001",
        "garage_code": "GAR001",
        "line_code": "FORBSB",
        "origin_terminal_code": "FOR",
        "destination_terminal_code": "BSB",
        "departure_at": "2026-12-10T08:00:00",
        "expected_arrival_at": "2026-12-10T11:00:00",
        "status": "scheduled",
        "updated_at": "2026-12-01T10:00:00Z"
      }
    ]
  }'
```

`departure_at` e `expected_arrival_at` usam o formato `YYYY-MM-DDTHH:MM:SS`, sem fuso. A partida é lida no fuso da origem e a chegada no fuso do destino. Os dois instantes são gravados em UTC.

O mesmo `external_id` não cria outra viagem. Uma carga com `updated_at` mais antigo é ignorada. Um item inválido não impede os demais itens do lote. Cada item volta com `created`, `updated`, `ignored` ou `failed`.

### Alocação

`POST /trips/{id}/allocate`

```bash
curl -X POST http://localhost:8080/trips/1/allocate \
  -H "Content-Type: application/json" \
  -d '{
    "driver_registration": "00000001",
    "vehicle_prefix": "BUS001"
  }'
```

A operação exige viagem existente e agendada, motorista e veículo existentes e da mesma garagem. O período do veículo vai da partida até a chegada. O período do motorista segue até a chegada mais `DRIVER_MIN_REST`. Uma nova alocação da mesma viagem substitui a anterior. Se a nova alocação conflitar, a transação restaura a anterior.

### Cancelamento

`POST /trips/{id}/cancel`

```bash
curl -X POST http://localhost:8080/trips/1/cancel
```

O status passa a `cancelled` e a alocação é removida na mesma transação. A viagem permanece no histórico. A segunda chamada devolve sucesso e informa que a viagem já estava cancelada.

### Escala diária

`GET /garages/{code}/daily-schedule?date=YYYY-MM-DD`

```bash
curl "http://localhost:8080/garages/GAR001/daily-schedule?date=2026-12-10"
```

A data é a data local da partida, no fuso do terminal de origem. Uma saída às 23:30 que chega no dia seguinte continua na escala do dia da saída. Os horários da resposta voltam ao fuso de cada terminal.

### Exportação

`GET /garages/{code}/export?date=YYYY-MM-DD`

```bash
curl -o escala.txt \
  "http://localhost:8080/garages/GAR001/export?date=2026-12-10"
```

O arquivo é ASCII, com uma quebra de linha LF depois de cada registro. Cada registro tem 80 bytes:

| Registro | Conteúdo |
|---|---|
| `1` | Garagem, data da escala e instante de geração em UTC |
| `2` | Uma viagem: sequência, identificadores, terminais, horários locais, motorista, veículo e situação |
| `9` | Totais de viagens, canceladas e pendentes |

A situação da viagem é `A` quando está alocada, `P` quando está agendada sem alocação e `C` quando está cancelada. Sem alocação, a matrícula vai zerada e o prefixo do veículo vai em branco.

## Testes

Os testes de integração apagam e recriam os dados do banco apontado por `TEST_DATABASE_URL`. Use um banco exclusivo.

```bash
docker compose exec postgres psql -U postgres -c "CREATE DATABASE trip_scheduler_test;"
goose -dir migrations postgres "$TEST_DATABASE_URL" up
```

```bash
set -a
source .env
set +a

go test ./internal/service/... -v
go test ./tests/integration/... -v
go test ./... -v
go test -race ./...
```

Para repetir a disputa pelo mesmo motorista:

```bash
go test ./tests/integration \
  -run TestConcurrentAllocations_SameDriver \
  -count=20
```

Não use `t.Parallel()` nesses testes. Eles compartilham o mesmo banco.

## Decisões de arquitetura

A API está separada em handler, service, repository, DTO e config. O handler valida a entrada HTTP. O service aplica as regras. O repository grava e lê no PostgreSQL.

A constraint GiST sobre `TSTZRANGE` é quem impede duas alocações do mesmo motorista ou do mesmo veículo de se sobreporem. O intervalo é `[)`: inclui o início e exclui o fim. Não há uma consulta de conflito antes do `INSERT`, porque essa consulta abriria uma janela entre a leitura e a escrita.

Alocação e cancelamento usam uma transação. A alocação bloqueia a viagem, o motorista e o veículo com `FOR UPDATE` antes de substituir o registro. O cancelamento altera o status e apaga a alocação antes do commit.

Os horários recebidos são convertidos para `TIMESTAMPTZ`. A escala e o TXT devolvem o relógio local de cada terminal.

O descanso do motorista entra só no período do motorista. O veículo fica ocupado apenas entre a partida e a chegada.

Quando a sincronização muda o horário de uma viagem que já tem alocação, os dois períodos são recalculados na mesma transação. A constraint GiST recusa a escrita se o novo horário colidir com outra alocação, e o PostgreSQL desfaz também a alteração da viagem.

## Limitações

- Não há autenticação nem autorização.
- Não há métricas, tracing nem OpenAPI.
- Não há teste de carga com grande volume de requisições.
- As migrations são manuais. Subir o Compose não cria as tabelas.
- Uma sincronização mais nova pode atualizar os dados de uma viagem já cancelada, mas não volta o status para `scheduled`.

## Tempo de desenvolvimento

O trabalho registrado no Git ocorreu em 1º de dezembro de 2026. A estimativa abaixo usa o intervalo entre os commits, não um controle de horas separado.

| Etapa | Intervalo aproximado |
|---|---|
| Estrutura inicial, health check e conexão | 19:00–19:23 |
| Modelagem e migrations | 19:23–19:43 |
| Sincronização de viagens | 19:43–20:07 |
| Alocação de motoristas e veículos | 20:07–20:55 |
| Cancelamento | 20:55–21:14 |
| Consulta da escala | 21:14–21:47 |
| Exportação TXT | 21:47–22:07 |
| Testes | 22:07–22:18 |
| Documentação e entrega | 22:18–22:40 |
| Total | cerca de 3h40 |

