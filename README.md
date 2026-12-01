# Nutritiouz

Protótipo funcional de apoio nutricional que reúne, em uma só plataforma, o paciente, o seu
próprio nutricionista e recursos de inteligência artificial para os dois. O paciente registra
as refeições manualmente ou com ajuda da IA (foto, texto e voz) e pede substituições,
sugestões e equivalências calóricas; o nutricionista prescreve alimentos e limites, acompanha
o diário, registra consultas com resumo por IA e avalia cada interação do paciente com a IA,
e essa avaliação chega ao paciente por um chat em tempo real.

Projeto desenvolvido como Trabalho de Conclusão de Curso do Bacharelado em Sistemas de
Informação da Universidade Federal Fluminense (UFF), em 2026. É um protótipo para
demonstração, executado localmente; não é um produto em produção.

> As estimativas da IA são aproximações e podem conter erros. O sistema não substitui o
> acompanhamento de um nutricionista.

## Funcionalidades

**Paciente**
- Diário do dia com as quatro refeições, anel de calorias e totais de macronutrientes.
- Registro manual, seleção em lote e registro assistido por IA a partir de foto, texto ou
  ditado, sempre com revisão antes de gravar.
- Estimativa de macronutrientes, substituição de alimento, sugestão do melhor alimento e
  equivalência calórica por IA.
- Limites, anotações e substituições definidos pelo nutricionista, vistos no próprio diário.
- Consumo calórico de 7 e 30 dias e histórico de peso.
- Chat com o nutricionista.

**Nutricionista**
- Convite ou cadastro de pacientes e lista com indicadores de novidades.
- Prescrição de alimentos com tags de refeição, substituições, limites de calorias por
  refeição, macronutrientes do dia e anotações.
- Histórico de refeições do paciente e consumo calórico.
- Histórico de IA do paciente, com avaliação (concordo/discordo) e comentário em cada interação.
- Consultas com resumo gerado por IA e estimativa de macronutrientes no cadastro de alimentos.
- Chat com o paciente.

**Ciclo de supervisão da IA.** Cada recomendação da IA e cada registro por foto, texto ou voz
fica gravado com o contexto que o produziu, o modelo usado, os tokens e a latência. O
nutricionista vinculado audita essas interações depois da resposta, e o juízo dele volta ao
paciente pelo chat.

## Arquitetura

| Camada | Tecnologia |
|---|---|
| Frontend | Angular 21 (componentes standalone), TypeScript, Angular Material, Tailwind CSS 4, Chart.js |
| Backend | Go 1.23, Gin, GORM, JWT em cookie HttpOnly, bcrypt |
| Banco de dados | MySQL 8 (Docker Compose em desenvolvimento) |
| IA | API da OpenAI: `gpt-6-luna` (texto e visão) e `gpt-4o-mini-transcribe` (ditado) |
| Tempo real | Server-Sent Events |

A chave da OpenAI fica só no backend; o navegador nunca fala com o provedor. Detalhes em
[`docs/backend-architecture.md`](docs/backend-architecture.md),
[`docs/guidelines-frontend.md`](docs/guidelines-frontend.md) e
[`docs/guidelines-database.md`](docs/guidelines-database.md).

```
api/        API REST em Go (handlers, schemas, camada de IA, SQL do banco)
frontend/   aplicação Angular dos dois perfis
docs/       especificação de requisitos, casos de uso, arquitetura e roteiro de demonstração
```

## Como executar

**Pré-requisitos:** Docker com Docker Compose, Go 1.23 ou superior, Node.js com o Angular CLI
(`npm i -g @angular/cli`) e uma chave da API da OpenAI para as funções de IA.

1. Configure as variáveis de ambiente da API:

   ```bash
   cp api/.env.example api/.env
   ```

   Preencha `JWT_SECRET` com um valor longo e aleatório e `OPENAI_KEY` com a sua chave. Os
   valores de banco do exemplo já casam com o `docker-compose.yml`. O `api/.env` não é
   versionado.

2. Suba o banco. Na primeira execução, o MySQL cria as tabelas (`api/db/tables.sql`) e carrega
   o cenário de demonstração (`api/db/seed.sql`):

   ```bash
   docker-compose up -d
   ```

   Para recomeçar do zero: `docker-compose down -v && docker-compose up -d`. Bancos criados
   antes de uma mudança de esquema recebem os arquivos de `api/db/migrations/`, aplicados à mão
   e em ordem.

3. Suba a API (porta 8080):

   ```bash
   cd api
   go run main.go
   ```

4. Suba o frontend (http://localhost:4200):

   ```bash
   cd frontend
   npm install
   ng serve
   ```

**Contas de demonstração** (senha `demo1234`, só para uso local):

| Perfil | E-mail |
|---|---|
| Nutricionista | `nutri@demo.com` |
| Paciente com dados | `joao@demo.com` |
| Paciente sem dados | `maria@demo.com` |
| Usuário com convite pendente | `carlos@demo.com` |

O roteiro completo da demonstração está em [`docs/demo-runbook.md`](docs/demo-runbook.md).

## Testes

```bash
cd api
go test ./...
```

Os testes da API incluem testes de integração que usam o MySQL do `docker-compose`; sem o
banco no ar, eles são pulados. O cliente da OpenAI é testado contra um servidor local que
imita a API, e nenhum teste chama o serviço real.

## Documentação

- [`docs/especificacao-requisitos.md`](docs/especificacao-requisitos.md): 88 requisitos
  funcionais e 52 não funcionais, com o código que realiza cada um.
- [`docs/casos-de-uso.md`](docs/casos-de-uso.md): casos de uso dos dois perfis.
- [`docs/arquitetura-alvo.md`](docs/arquitetura-alvo.md): análise do protótipo e proposta de
  evolução (aplicativo móvel com Capacitor, nuvem). É proposta, não está implementada.

## Uso de IA no desenvolvimento

Assistentes de programação baseados em modelos de linguagem (GitHub Copilot e Claude Code)
apoiaram a escrita de código, de testes e da documentação, e algumas telas foram geradas com o
auxílio dessas ferramentas. O código foi revisado e integrado pelo autor por meio de pull
requests.

## Licença

Todos os direitos reservados. O código está aberto apenas para consulta e para a avaliação
acadêmica do TCC; copiar, modificar, distribuir ou usar o projeto, inclusive comercialmente,
depende de autorização prévia e por escrito do autor. Veja [`LICENSE`](LICENSE).
