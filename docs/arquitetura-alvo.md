# Arquitetura Alvo — Nutritiouz (Web para o nutricionista, iOS e Android para o paciente)

> **Natureza deste documento.** Análise técnica do MVP existente (*as-is*) e definição da
> arquitetura, das tecnologias e da *stack* que devem ser aplicadas ao Nutritiouz (*to-be*),
> considerando que o **nutricionista usa a plataforma pela Web** e o **paciente usa um aplicativo
> iOS e Android**. Serve de base para a seção de Materiais e Métodos do artigo e para a defesa.
>
> **Regra de leitura.** Tudo o que está na seção 3 descreve o código como ele existe hoje e traz
> a evidência (arquivo e linha). Tudo a partir da seção 4 é **proposta**: não está implementado
> e não deve ser apresentado como pronto. Os requisitos novos (seção 13) continuam a numeração de
> [`especificacao-requisitos.md`](especificacao-requisitos.md) para facilitar a migração futura.
>
> **Documentos relacionados:** [`projeto-nutritiouz.md`](projeto-nutritiouz.md) ·
> [`especificacao-requisitos.md`](especificacao-requisitos.md) · [`casos-de-uso.md`](casos-de-uso.md) ·
> [`backend-architecture.md`](backend-architecture.md) · [`guidelines-frontend.md`](guidelines-frontend.md) ·
> [`guidelines-database.md`](guidelines-database.md)

---

## 1. Escopo e método

O documento responde a três perguntas:

1. **O que o MVP entrega hoje e com quais limitações estruturais?** (seção 3)
2. **Que arquitetura e que tecnologias devem sustentar o produto com dois clientes distintos,
   Web e mobile nativo?** (seções 4 a 12)
3. **Que requisitos novos essa arquitetura introduz, quais alternativas foram descartadas e em
   que ordem as mudanças devem acontecer?** (seções 13 a 17)

O levantamento do *as-is* foi feito por leitura do código-fonte do repositório em setembro de
2026. As decisões do *to-be* foram avaliadas contra os requisitos não funcionais já
especificados (RNF-01 a RNF-52), contra as exigências das lojas de aplicativos e contra a Lei
Geral de Proteção de Dados (LGPD), dado que o sistema trata dados de saúde.

---

## 2. Contexto e restrições

### 2.1 Decisões fixas

| Tema | Decisão |
|---|---|
| Cliente do paciente | Aplicativo **iOS e Android** construído com **Angular + Capacitor**, escolhido por filtros eliminatórios e matriz de decisão ponderada (seção 14.1) |
| Cliente do nutricionista | **Web** (SPA Angular atual) |
| Backend | Mantido em **Go + Gin + GORM + MySQL** |
| Infraestrutura | **AWS**, região `sa-east-1` (São Paulo) |
| Natureza do trabalho | MVP acadêmico de um único desenvolvedor; custo mensal de operação deve permanecer baixo |

### 2.2 Restrições do projeto

- **Equipe de uma pessoa.** Toda decisão que duplica código-base (dois apps nativos, um
  frontend por plataforma) ou introduz uma segunda linguagem de cliente foi descartada por
  custo de manutenção, não por mérito técnico.
- **Custo.** A infraestrutura alvo deve caber em dezenas de dólares por mês. Componentes que só
  fazem sentido com escala horizontal (balanceador dedicado, cache distribuído, filas) entram
  apenas como evolução.
- **Domínio de saúde.** Peso, altura, alergias, objetivo e registros de consulta são dados
  pessoais sensíveis (LGPD, art. 5º, II). Isso impõe consentimento específico, minimização do
  que é enviado a terceiros e regras de retenção, e restringe o modelo de monetização.

### 2.3 Impacto do modelo de negócio na arquitetura

O modelo proposto em [`projeto-nutritiouz.md`](projeto-nutritiouz.md) (seção 4) prevê acesso
gratuito com anúncios e limites de uso da IA por plano. Dois efeitos arquiteturais:

- **Quotas de IA por plano** precisam existir no backend desde o início (contador por usuário e
  período, resposta específica ao atingir o limite). Ver seção 8.
- **Anúncios em app de saúde conflitam com a App Store.** A diretriz 5.1.3 da Apple proíbe usar
  dados coletados em contexto de saúde para publicidade. A recomendação é **não exibir anúncios
  no aplicativo** e sustentar o modelo por planos. A decisão deve constar no artigo como
  consequência de conformidade, não como escolha comercial.

---

## 3. Arquitetura atual (*as-is*)

### 3.1 Visão geral

Monorepo com dois runtimes independentes e um serviço externo de IA. O frontend é uma única
SPA responsiva que atende os dois perfis; o backend é uma API REST pensada exclusivamente para
navegador (sessão em cookie).

```mermaid
flowchart LR
  subgraph Cliente["Navegador"]
    SPA["SPA Angular 21<br/>usuário + nutricionista<br/>(um único bundle)"]
  end
  subgraph AWS_atual["AWS (atual)"]
    CF["CloudFront + S3<br/>(estáticos e proxy /api)"]
    EC2["EC2<br/>container Docker da API Go"]
    DB[("MySQL 8<br/>no próprio host")]
  end
  OpenAI["OpenAI<br/>chat completions"]

  SPA -- "HTTPS, cookie HttpOnly" --> CF
  CF -- "/api → :8080" --> EC2
  EC2 --> DB
  EC2 -- "HTTPS, chave no servidor" --> OpenAI
```

### 3.2 Stack e componentes

| Camada | Tecnologia (versão) | Observações |
|---|---|---|
| Frontend | Angular 21 (standalone), Angular Material 21, Tailwind CSS 4, Chart.js 4 + ng2-charts, RxJS 7.8, Zone.js | `provideZoneChangeDetection` em `frontend/src/app/app.config.ts:12` |
| Backend | Go 1.23 (`api/go.mod:3`), Gin 1.10, GORM 1.25, golang-jwt v5, bcrypt | Dockerfile usa `golang:1.25.1` (`api/Dockerfile:1`), single-stage |
| Banco | MySQL 8.0.35 | 13 tabelas; schema SQL manual em `api/db/tables.sql` e `api/db/migrations/` |
| IA | OpenAI via HTTP puro (`api/ai/client.go`) | `gpt-6-luna` (texto e visão, constante `ai.ChatModel`; substituiu o `gpt-4.1-mini`, que sai da API em 14/01/2027) e `gpt-4o-mini-transcribe` (ditado), fixos em código; JSON mode, `max_completion_tokens`, raciocínio desligado e temperatura 0,2, exceto na equivalência calórica (raciocínio `low`, sem temperatura); timeout 15 s e retry 3× nas operações de texto, 45 s (foto) e 30 s (descrição e transcrição) com retry 2× |
| Captura de mídia | APIs Web padrão | Foto por `<input type="file" capture="environment">` com redução para 1 024 px no cliente (`shared/image-resize.ts`); voz por `getUserMedia` + `MediaRecorder` (`shared/audio-recorder.service.ts`), WebM no Chrome/Android e MP4 no Safari/iOS |
| Autenticação | JWT HS256 em cookie `Authorization` HttpOnly + Secure + SameSite=Lax | 30 dias (usuário) / 24 h (nutricionista); sem *refresh token* |
| Deploy web | GitHub Actions → S3 + CloudFront | `.github/workflows/deploy-frontend.yml` |
| Deploy API | GitHub Actions → Docker Hub (`latest`) → EC2 via runner self-hosted | `.github/workflows/api-ci.yml` |

### 3.3 Pontos fortes a preservar

- **Separação de papéis** consistente em três camadas: guards no Angular, middlewares no Gin
  (`RequireAuth`, `RequireNutritionistAuth`) e verificação de propriedade do recurso em cada
  handler (`verifyPatientOwnership`). Atende RNF-06.
- **IA sempre no backend**, com chave restrita ao servidor (RNF-09), prompts com salvaguardas
  (RN-17), saída forçada em JSON (RNF-46) e **histórico auditável** de cada interação
  (`UserAiHistory`, RNF-42), fechado pelo ciclo de feedback do nutricionista (RNF-49).
- **Degradação controlada**: falha da IA não impede registro alimentar nem finalização de
  consulta (RNF-11, RF-67).
- **Captura de mídia por APIs Web padrão** (foto por `<input capture>`, voz por
  `MediaRecorder`), com redução da imagem no cliente e revisão humana antes de gravar
  (RF-79). Por não depender de API nativa, o mesmo código roda no navegador e na WebView do
  app (seção 5.2).
- **Integridade referencial** declarada, com regras de unicidade no banco e não só no código
  (RNF-16, RN-05, RF-71).
- Documentação de requisitos, casos de uso e arquitetura já existente e rastreável ao código.

### 3.4 Dívidas técnicas com evidência

| # | Dívida | Evidência | Requisito afetado | Impacto no cenário mobile |
|---|---|---|---|---|
| D-01 | Sessão **apenas por cookie**; o middleware só lê `ctx.Cookie("Authorization")` | `api/middleware/requireAuth.go:35` | RE-06 | **Bloqueante.** O WebView do Capacitor tem origem `capacitor://localhost` (iOS) / `https://localhost` (Android); toda chamada à API é *cross-site* e o cookie `SameSite=Lax` não é enviado |
| D-02 | CORS aceita **uma única origem** | `api/router/router.go:17` | RNF-07 | Bloqueante: o app precisa de origem própria na lista |
| D-03 | API só alcançável via proxy do CloudFront; sem domínio próprio com TLS | `deploy-frontend.yml`, `environment.prod.ts` (`/api` relativo) | RNF-02 | Bloqueante: iOS (ATS) e Android bloqueiam HTTP em texto claro |
| D-04 | Sem *refresh token*; sessão de 30 dias num único JWT | `api/handler/auth-handler.go:53` | RNF-03 | Um token longo em dispositivo móvel amplia a janela de comprometimento |
| D-05 | Sem versionamento de API (`/api` sem `/v1`) | `api/router/routes.go` | — | Apps publicados não podem ser atualizados junto com a API |
| D-06 | Bundle inicial único de **1,46 MB**; todas as rotas com import estático | `frontend/src/app/app.routes.ts`; `frontend/dist/nutritiouz/browser/main-*.js`; budget de aviso 1 MB em `angular.json:48` | RNF-33 | Paciente carrega as telas do nutricionista; *cold start* lento em Android intermediário |
| D-07 | Modelo de IA fixo em código, em oito pontos | `api/handler/ai-handler.go:20,117,171,214`; `api/handler/nutritionist-consultation-handler.go:344`; `api/handler/ai-food-photo-handler.go:80`; `api/handler/ai-food-text-handler.go:60,100` | RE-04 | Impede troca de modelo/provedor sem novo deploy |
| D-08 | Histórico de IA **não registra** modelo, versão do prompt, tokens nem latência; registro por foto, texto e voz **não grava** histórico algum | `api/handler/ai-history-helper.go`; tabela `UserAiHistory`; `FoodPhotoHandler`, `FoodTextHandler` | RNF-42, RNF-43 | Impede reportar custo e latência no artigo; as operações de IA mais usadas no app ficam fora da supervisão do nutricionista |
| D-09 | Sem *rate limiting* em login nem em `/ai/*` | `api/router/routes.go` | — | Exposição a força bruta e a consumo abusivo de tokens |
| D-10 | Sem *health check*, logs em texto plano, sem métricas | `api/config/logger.go`; ausência de rota `/health` | — | Sem sinal para orquestrador nem para alarmes |
| D-11 | Fuso horário fixo em −3 h no servidor | RN-19; `ListMealsHandler`, `ShowSessionInfoHandler` | RN-19 | Diário mostra o dia errado quando o paciente muda de fuso |
| D-12 | Migrations SQL aplicadas à mão, sem ferramenta nem tabela de versão | `api/db/migrations/00N-*.sql`; `guidelines-database.md` §10 | RNF-40 | Risco de divergência entre ambientes |
| D-13 | CI publica só `latest`, executa `docker system prune -a -f` em produção e injeta segredos por `--env-file /etc/environment`; **nenhum** workflow roda lint ou testes | `.github/workflows/api-ci.yml:41,52,56` | RNF-39 | Sem rollback; deploy sem verificação |
| D-14 | `api/.env` **versionado no repositório** | `git ls-files api/.env` | RNF-08 | Segredos expostos no histórico; precisam ser rotacionados |
| D-15 | Dockerfile single-stage (~1 GB) e três versões distintas de Go (1.23, 1.24, 1.25) | `api/Dockerfile:1`; `api/go.mod:3,5` | — | Imagem grande e ambiente irreprodutível |
| D-16 | Karma (deprecado) com 12 specs, 3 com testes reais; 4 arquivos de teste Go dependentes de MySQL real | `frontend/angular.json`; `api/handler/*_test.go` | RNF-39 | Baixa cobertura das peças que o mobile vai tocar (auth, interceptor, store) |
| D-17 | `<html lang="en">` com conteúdo pt-BR; sem `registerLocaleData` | `frontend/src/index.html:2` | RNF-27 | Leitores de tela pronunciam em inglês |
| D-18 | Responsividade em SCSS `max-width` ad-hoc; breakpoints Tailwind configurados e não usados | 20 arquivos `.scss`; `frontend/src/tailwind.css` | RNF-33 | Layout não é *mobile-first* de fato |

As dívidas D-01 a D-03 são **pré-requisitos** do aplicativo: sem resolvê-las o app não fala
com a API. As demais são melhorias de qualidade, segurança e operação.

---

## 4. Visão da arquitetura alvo (*to-be*)

### 4.1 Princípios

1. **Um backend, dois clientes, uma API versionada.** O mesmo servidor Go atende o Web e o app;
   o contrato `/api/v1` é estável porque o app publicado nas lojas não pode ser atualizado no
   mesmo instante que o servidor.
2. **Um código-base de cliente.** O app é o mesmo projeto Angular, com um conjunto de rotas
   próprio para o paciente e uma configuração de build para o Capacitor. Nenhuma tela é
   reescrita.
3. **Segurança por padrão.** Token de acesso curto e *refresh* rotativo no app; cookie HttpOnly
   mantido no Web; segredos fora do repositório; TLS em toda comunicação.
4. **IA sempre pelo backend**, com provedor abstraído, saída estruturada, quota por usuário e
   rastreabilidade completa (modelo, prompt, tokens, latência).
5. **Custo mínimo e operação simples.** Serviços gerenciados só onde eliminam trabalho
   operacional real (banco, TLS, segredos, logs).

### 4.2 Diagrama de contêineres alvo

```mermaid
flowchart TB
  subgraph Pacientes["Paciente"]
    APP["App iOS / Android<br/>Angular 21 + Capacitor<br/>Bearer + refresh em Keychain/Keystore"]
  end
  subgraph Nutris["Nutricionista"]
    WEB["SPA Web Angular 21<br/>cookie HttpOnly"]
  end
  subgraph AWS["AWS sa-east-1"]
    CDN["CloudFront + S3<br/>SPA Web e páginas públicas<br/>(privacidade, exclusão de conta)"]
    API["API Go (Gin)<br/>/api/v1 · App Runner<br/>healthz · readyz · slog JSON"]
    RDS[("Amazon RDS MySQL 8<br/>criptografado, backup 7 d")]
    SSM["SSM Parameter Store<br/>segredos"]
    CW["CloudWatch<br/>logs e alarmes"]
    SES["Amazon SES<br/>e-mail transacional"]
  end
  LLM["Provedor de IA<br/>(OpenAI via LLMProvider)"]
  FCM["Firebase Cloud Messaging<br/>→ APNs / Android"]
  LOJAS["App Store · Google Play"]

  APP -- "HTTPS Bearer" --> API
  WEB -- "HTTPS cookie" --> CDN
  CDN -- "/api → api.dominio" --> API
  API --> RDS
  API -. "lê na inicialização" .-> SSM
  API -. "logs" .-> CW
  API -- "recuperação de senha, convite" --> SES
  API -- "push (convite, chat)" --> FCM
  FCM -.-> APP
  API -- "chat completions, JSON schema" --> LLM
  LOJAS -. "distribuição" .-> APP
```

### 4.3 Resumo da stack alvo

| Camada | Tecnologia | Papel |
|---|---|---|
| App do paciente | Angular 21 + **Capacitor** (versão fixada) | Shell nativo iOS/Android sobre o mesmo código Angular |
| Web do nutricionista | Angular 21 (SPA) | Mantido; passa a carregar só as rotas do seu perfil |
| API | Go 1.24 + Gin + GORM | Mantida; ganha `/v1`, Bearer + refresh, rate limit, health, `slog` |
| Banco | MySQL 8 em **Amazon RDS** | Gerenciado, criptografado, com backup e PITR |
| IA | OpenAI atrás de interface `LLMProvider` | Modelo por configuração; *structured outputs*; quotas |
| Push | **Firebase Cloud Messaging** | Cobre Android e iOS (APNs) |
| E-mail | **Amazon SES** | Recuperação de senha, convites |
| Hospedagem da API | **AWS App Runner** (alvo) / EC2 + Caddy (fase 1) | TLS incluído, escala a uma instância |
| Estáticos | S3 + CloudFront | SPA Web e páginas públicas obrigatórias pelas lojas |
| Segredos | SSM Parameter Store (SecureString) | Substitui `.env` e `/etc/environment` |
| Observabilidade | CloudWatch Logs + alarmes | Logs JSON com `request_id` |
| CI/CD | GitHub Actions | Lint + testes em PR; imagem por SHA; AAB Android automatizado |
| Testes | Vitest, Playwright, `go test` com MySQL em container | Substitui Karma; adiciona e2e |

---

## 5. Clientes

### 5.1 Um projeto Angular, dois conjuntos de rotas, duas configurações de build

Não se propõe um *workspace* com múltiplas bibliotecas (Nx ou similar). O custo de extrair
`domain`, `data-access`, `ui` em pacotes separados não se paga para um desenvolvedor e dois
aplicativos. O que precisa ser separado é **por perfil**, não por camada:

| Peça | Hoje | Alvo |
|---|---|---|
| Rotas | `app.routes.ts` com import estático de todos os componentes | `app.routes.ts` (Web) com `loadChildren` para `user.routes.ts` e `nutritionist.routes.ts`; `app.routes.mobile.ts` contendo **apenas** autenticação e rotas do paciente |
| Ambiente | `environment.ts` / `environment.prod.ts` (`/api` relativo) | Adiciona `environment.mobile.ts` com `apiBaseUrl` **absoluto** (`https://api.<domínio>/api/v1`) e `platform: 'mobile'` |
| Build | Uma configuração `production` | Adiciona `configuration: mobile` em `angular.json` com `fileReplacements` e `outputPath` próprio; `capacitor.config.ts` aponta `webDir` para esse diretório |
| Código compartilhado | `shared/` | Mantido; opcionalmente exposto como alias `@nutritiouz/shared` via `tsconfig.paths` |
| Interceptor HTTP | Adiciona `withCredentials` | Passa a decidir por ambiente: cookie no Web, `Authorization: Bearer` no app, com *refresh* transparente (seção 6) |

Resultado esperado: o binário do app não contém as telas do nutricionista nem o Chart.js fora
da rota do dashboard, e o Web passa a carregar cada perfil sob demanda. Extração de
bibliotecas só se justifica se surgir um terceiro aplicativo (registrado como estágio 2).

### 5.2 Aplicativo do paciente (Capacitor)

A escolha do Capacitor frente a Flutter, React Native, Kotlin Multiplatform, desenvolvimento
nativo e PWA está justificada na seção 14.1. Esta seção trata apenas de como aplicá-lo.

**Por que Capacitor e não Ionic Framework.** O Ionic é uma biblioteca de componentes
opcional sobre o Capacitor. Adotá-lo significaria reescrever a interface Material. O
Capacitor sozinho entrega o que interessa: empacotamento nativo, acesso às lojas e *plugins*
para recursos do dispositivo.

**Plugins previstos**

| Plugin | Uso | Fase |
|---|---|---|
| `@capacitor/app` | Botão voltar do Android como navegação do roteador; eventos de *pause/resume* | 2 |
| `@capacitor/status-bar`, `@capacitor/splash-screen` | Aparência nativa e *splash* | 2 |
| `@capacitor/keyboard` | Redimensionar a *view* quando o teclado cobre um `mat-dialog` com campo de entrada | 2 |
| `@capacitor/network` | Detectar ausência de rede; exibir banner; desabilitar ações de IA | 2 |
| Armazenamento seguro (Keychain / Android Keystore, ex.: `capacitor-secure-storage-plugin`) | Guardar o *refresh token* | 2 |
| `@capacitor/push-notifications` | Receber push de convite e de mensagem ou feedback do nutricionista no chat | 4 |
| `@capacitor/local-notifications` | Lembretes de registro de refeição, agendados no dispositivo, sem servidor | 4 |
| `@capacitor/camera` | **Só se necessário**: substituto do `<input capture>` caso a validação em dispositivo mostre falha na abertura da câmera pela WebView | 2 |

`@capacitor/preferences` **não** deve guardar tokens: é armazenamento em texto claro
(SharedPreferences / UserDefaults).

**Câmera e microfone sem plugin.** O registro por foto e por voz já está implementado com APIs
Web padrão (seção 3.2) e roda na WebView sem reescrita: o `<input type="file"
capture="environment">` abre a câmera pelo seletor de arquivos da WebView, e o
`getUserMedia` + `MediaRecorder` grava o áudio (o serviço já escolhe MP4 no iOS e WebM no
Android). A origem do Capacitor (`capacitor://localhost` / `https://localhost`) é contexto
seguro, então `mediaDevices` está disponível. O trabalho de fase 2 é declarar as permissões:

| Plataforma | Declaração | Texto exibido ao paciente (exemplo) |
|---|---|---|
| iOS (`Info.plist`) | `NSCameraUsageDescription` | "Para registrar sua refeição pela foto do prato." |
| iOS (`Info.plist`) | `NSPhotoLibraryUsageDescription` | "Para escolher uma foto de refeição da galeria." |
| iOS (`Info.plist`) | `NSMicrophoneUsageDescription` | "Para você ditar o que comeu." |
| Android (`AndroidManifest.xml`) | `CAMERA`, `RECORD_AUDIO` | Pedido em tempo de execução, repassado à WebView pelo Capacitor |

A validação em dispositivo físico da fase 2 deve cobrir os dois fluxos nas duas plataformas
(abrir câmera, escolher da galeria, gravar, negar permissão e conceder depois).

**Ajustes de interface para WebView**

- *Safe areas*: `viewport-fit=cover` no `index.html` e `env(safe-area-inset-*)` na barra
  superior e em qualquer barra inferior; `StatusBar.overlaysWebView` coerente.
- Botão voltar do Android: interceptar e delegar ao `Location.back()`; sair do app apenas na
  rota raiz (hoje o comportamento padrão fecharia o app em qualquer tela).
- Campos numéricos com `inputmode="decimal"`. Em pt-BR o teclado decimal do iOS usa vírgula; a
  função `preventDecimal` (RNF-34) precisa aceitar esse caso.
- `window:beforeunload` não existe no app. Só afeta telas do nutricionista hoje
  (`consultation-detail`), mas qualquer formulário longo do paciente deve usar o evento `pause`
  do plugin App.
- Sem transições nativas nem *pull-to-refresh*. Registrar como limitação conhecida da abordagem.

### 5.3 Web do nutricionista

Permanece uma SPA. Ganha carregamento sob demanda do seu perfil e pode, opcionalmente, virar
PWA instalável (manifesto e *service worker*) para uso em consultório. Nenhuma outra mudança
funcional.

### 5.4 Desempenho do cliente

| Métrica | Hoje | Meta | Como |
|---|---|---|---|
| Bundle inicial Web | 1,46 MB | ≤ 1 MB | Lazy loading por perfil; Chart.js só na rota do dashboard |
| Bundle do app | 1,46 MB (todo o código) | ~700–800 KB | `app.routes.mobile.ts` sem o perfil do nutricionista |
| *Cold start* do app | não medido | ≤ 3 s até tela interativa em Android intermediário | Menos JavaScript para analisar; *splash* nativo |
| Detecção de mudanças | Zone.js | Zoneless (fase 5) | Migrar `AppContext` de `BehaviorSubject` para *signals* antes de `provideZonelessChangeDetection()` |

No app o JavaScript não trafega pela rede; o custo do bundle é tempo de *parse* e execução no
dispositivo. Por isso a meta é o *cold start*, não o tamanho de transferência.

---

## 6. Autenticação e sessão

### 6.1 Por que o modelo atual não serve ao app

O cookie `Authorization` é emitido sem domínio e com `SameSite=Lax`
(`api/handler/auth-handler.go:53`). No navegador isso funciona porque o CloudFront faz proxy
de `/api` na **mesma origem** da SPA. No Capacitor a página roda em `capacitor://localhost`
(iOS) ou `https://localhost` (Android): toda chamada à API é *cross-site*, o cookie não é
enviado e, mesmo com `SameSite=None`, o WKWebView do iOS descarta cookies de terceiros de forma
imprevisível. Contornos pela camada nativa (`CapacitorHttp`) existem, mas escondem a sessão do
código Angular e são frágeis. **Bearer token no app é obrigatório, não opcional.**

### 6.2 Modelo adotado (Opção A): cookie no Web, Bearer + *refresh* no app

| Aspecto | Web (nutricionista) | App (paciente) |
|---|---|---|
| Token de acesso | JWT em cookie HttpOnly + Secure + SameSite=Lax, como hoje | JWT em memória, enviado em `Authorization: Bearer`; validade **≤ 15 min** |
| Renovação | Não muda (24 h) | *Refresh token* opaco, validade **≤ 30 dias**, **rotativo** a cada uso, guardado em Keychain/Keystore |
| Revogação | Logout expira o cookie | Logout revoga o *refresh* do dispositivo; "encerrar todas as sessões" revoga a família |
| Claims adicionais | `jti`, `typ=access`, `aud=web` | `jti`, `typ=access`, `aud=mobile` |

**Regras do servidor**

- O middleware dá **precedência ao cabeçalho**: se vier `Authorization: Bearer`, não consulta
  cookie; se vier cookie, ignora Bearer. Evita confusão de identidade e reduz superfície CSRF.
- Só o **hash SHA-256** do *refresh token* é persistido, com `family_id`, `parent_id`,
  `device_id`, `user_agent`, `expires_at`, `revoked_at`.
- **Detecção de reuso**: apresentar um *refresh* já rotacionado revoga a família inteira
  (padrão recomendado em OAuth 2.0 Security Best Current Practice). Sem isso, "tabela de
  revogação" seria apenas logout.
- Exclusão de conta (RF-09) revoga todas as famílias e apaga os *device tokens*.
- Validação de expiração com `jwt.WithTimeFunc(services.GetCurrentTime)`, mantendo os testes
  determinísticos.

```mermaid
sequenceDiagram
  autonumber
  participant App as App (Capacitor)
  participant KS as Keychain/Keystore
  participant API as API /api/v1
  participant DB as MySQL

  App->>API: POST /auth/signIn (e-mail, senha, device_id)
  API->>DB: valida bcrypt e cria RefreshToken (hash, family_id)
  API-->>App: { accessToken (15 min), refreshToken (30 d) }
  App->>KS: guarda refreshToken
  App->>API: GET /meal (Authorization: Bearer access)
  API-->>App: 200
  Note over App,API: access expira
  App->>API: GET /meal (Bearer expirado)
  API-->>App: 401
  App->>KS: lê refreshToken
  App->>API: POST /auth/refresh { refreshToken }
  API->>DB: hash existe, não revogado, não expirado?
  API->>DB: revoga o atual, cria filho (parent_id) na mesma família
  API-->>App: { novo access, novo refresh }
  App->>KS: substitui refreshToken
  App->>API: repete GET /meal (fila de requisições liberada)
  Note over App,API: Reuso de refresh antigo (token vazado)
  App->>API: POST /auth/refresh { refresh já rotacionado }
  API->>DB: detecta reuso → revoga toda a família
  API-->>App: 401 (sessão encerrada em todos os dispositivos)
```

**Interceptor do app**: em 401 com *refresh* disponível, chama `/auth/refresh` uma única vez,
enfileira as requisições concorrentes durante a renovação e as repete; em 401 após a renovação
falhar, limpa o armazenamento e redireciona ao login.

### 6.3 Opção B registrada: Bearer nos dois clientes

Uma alternativa mais simples no servidor é unificar os fluxos: token de acesso em memória nos
dois clientes e *refresh* que, no Web, viaja em cookie HttpOnly restrito a
`Path=/api/v1/auth/refresh` e, no app, viaja no corpo. Vantagem: uma só tabela, um só fluxo,
metade da matriz de testes. Desvantagem: altera o Web que já funciona e expõe o token de acesso
ao JavaScript da SPA. Foi mantida a Opção A porque o cookie HttpOnly do Web é a proteção
existente contra XSS (RNF-02) e porque a mudança não é pré-requisito do app.

### 6.4 Decisões correlatas

- **Recuperação de senha por e-mail** deixa de ser desejável e passa a ser **bloqueadora de
  loja**: sem ela, quem esquece a senha só consegue excluir a conta. Depende do SES, que por
  isso entra na fase 1.
- **Sign in with Apple** só é exigido (diretriz 4.8) quando o app oferece login social de
  terceiros. Com e-mail e senha apenas, **não é necessário**. Isso é um argumento para não
  adicionar login com Google no escopo do TCC.
- **Cognito e Firebase Auth** foram descartados: a autenticação com dois papéis já existe e
  esses serviços adicionariam interface hospedada, dependência do fornecedor e a necessidade
  de mapear o papel `nutritionist` / `user`.

### 6.5 Novas tabelas (delta do modelo de dados)

```mermaid
erDiagram
  User ||--o{ RefreshToken : possui
  Nutritionist ||--o{ RefreshToken : possui
  User ||--o{ PasswordResetToken : solicita
  Nutritionist ||--o{ PasswordResetToken : solicita
  User ||--o{ DeviceToken : registra
  User ||--|| Consent : aceita
  User ||--o{ AiUsage : consome

  RefreshToken {
    int id PK
    int principal_id
    string principal_role
    char64 token_hash UK
    char36 family_id
    int parent_id
    string device_id
    string user_agent
    datetime expires_at
    datetime revoked_at
    datetime created_at
  }
  PasswordResetToken {
    int id PK
    int principal_id
    string principal_role
    char64 token_hash UK
    datetime expires_at
    datetime used_at
    datetime created_at
  }
  DeviceToken {
    int id PK
    int user_id FK
    string token UK
    string platform
    string app_version
    datetime last_seen_at
    datetime created_at
  }
  Consent {
    int id PK
    int user_id FK
    string terms_version
    datetime accepted_at
    string ip
  }
  AiUsage {
    int id PK
    int user_id FK
    date period_day
    int operations
    int prompt_tokens
    int completion_tokens
  }
  FoodMacroCache {
    int id PK
    string food_name_normalized
    int weight
    int calories
    int protein
    int carbs
    int fats
    string model
    datetime created_at
  }
```

Além das tabelas novas, `UserAiHistory` e `Consultation` ganham as colunas `model`,
`prompt_version`, `prompt_tokens`, `completion_tokens` e `latency_ms` (seção 8), e `User` ganha
`plan` (quotas).

---

## 7. API

| Tema | Proposta | Motivação |
|---|---|---|
| Versionamento | Montar o mesmo grupo de rotas em `/api` e `/api/v1` durante a transição; o Web migra junto com a API, o app já nasce em `/v1` | Versões antigas do app ficam vivas por meses nas lojas |
| Compatibilidade | `GET /api/v1/meta` retorna `min_app_version`; o app exige atualização quando estiver abaixo | Permite retirar compatibilidade de forma controlada |
| Erros | Envelope estável `{ code, message, details[] }` em todas as respostas de erro (hoje há dois formatos) | Cliente móvel com *parser* estrito; RFC 9457 citada como referência, sem adotar `type` URIs |
| Paginação | Offset/limit onde a lista puder crescer (histórico de IA, consultas); tetos atuais mantidos | Paginação por cursor foi descartada: superdimensionada para listas por paciente |
| Rate limiting | Em memória (`golang.org/x/time/rate`): login por IP e por e-mail; `/ai/*` por usuário | Uma instância; cache distribuído só com mais de uma réplica |
| Health | `GET /healthz` (processo vivo) e `GET /readyz` (ping no MySQL) | Exigido por App Runner/ECS e pelo Caddy da fase 1; barato |
| Logs | `log/slog` em JSON com `request_id` (middleware que gera/propaga `X-Request-ID`); sem PII nem dados de saúde | Zero dependências; base para alarmes no CloudWatch |
| Tracing | OpenTelemetry → X-Ray registrado como evolução | Logs + alarmes de 5xx e latência resolvem o porte atual |
| Contrato | `openapi.yaml` escrito *design-first* + `openapi-typescript` para gerar tipos TS | Contrato é entregável acadêmico útil; cliente gerado é secundário |
| Camada de serviço | Extrair `service/` **incrementalmente**, começando por auth, meal e ai | Big-bang de 47 rotas não cabe no cronograma; são as áreas que o app toca |
| Migrations | `goose` com SQL embutido (`embed.FS`) sobre os arquivos de `api/db/migrations/`; executado como passo separado do deploy | Aproveita o que existe; adiciona tabela de versão |
| Fuso horário | Cliente envia data local (`?day=` já existe) e cabeçalho `X-Timezone` (IANA); servidor remove o −3 h fixo | Corrige RN-19; o app torna o problema visível |
| CORS | `FRONTEND_ORIGINS` (lista) incluindo `capacitor://localhost` e `https://localhost`; requisições Bearer sem `AllowCredentials` | Resolve D-02 |
| Timeouts de IA | Limitar o tempo total de retry a ~20 s em rotas interativas (hoje 15 s × 3 tentativas pode passar de 45 s) | Redes móveis tornam a espera perceptível |
| Tempo real do chat | Manter o SSE já implementado (`GET .../chat/stream` por conversa e `GET /nutritionist/stream` para os indicadores do nutricionista, hub em memória). No app com Bearer, o `EventSource` nativo não envia cabeçalho `Authorization`: usar SSE sobre `fetch` (ex.: `@microsoft/fetch-event-source`) em vez de token na URL. Caddy, CloudFront e App Runner na frente precisam repassar o stream sem *buffer*, sem tempo limite de escrita e com tempo ocioso acima do *ping* de 25 s (validar o limite de duração de requisição do App Runner) | O cookie do Web já funciona; token em query string vaza em logs |

---

## 8. Inteligência Artificial

### 8.1 Abstração do provedor

Interface `LLMProvider` com um método `Complete(ctx, req) (resp, err)`, implementada
inicialmente por OpenAI. A interface precisa cobrir as três formas de uso que já existem:
texto, texto com imagem (foto do prato) e transcrição de áudio (`Transcribe`). Modelo, timeout
e limites de tokens passam a vir de configuração, substituindo os oito pontos com modelo fixo
(D-07). A abstração tem valor jurídico além do
técnico: permite avaliar provedores que mantenham os dados no país ou na conta AWS (Amazon
Bedrock, Azure OpenAI), relevante para a transferência internacional de dados sensíveis
(LGPD, art. 33).

### 8.2 Saída estruturada

Substituir `response_format: json_object` por **`json_schema` com `strict: true`**. O "exatamente
três substituições" de RF-24 deixa de depender do prompt e passa a ser garantido pelo esquema;
o `json.Unmarshal` frágil de RF-31 deixa de ser o único guardião do formato.

### 8.3 Rastreabilidade completa

> **Implementado em 12/2026** (migration `012-ai-call-metrics.sql`): `UserAiHistory` e `UserAiDraft` gravam `model`, `prompt_version`, `input_tokens`, `output_tokens`, `reasoning_tokens`, `latency_ms` e `attempts`; o registro por foto e por descrição já entrava no histórico desde a migration 011. Fica proposto o restante desta seção.

Cada interação passa a gravar `model`, `prompt_version`, `prompt_tokens`,
`completion_tokens` e `latency_ms`. Hoje `UserAiHistory` guarda entrada, contexto e saída, mas
não permite responder "quanto custou", "qual versão do prompt gerou isto" nem "qual foi a
latência". Esses campos são a base para os resultados quantitativos do artigo e completam
RNF-42.

O registro por foto, texto e voz passa a gravar `UserAiHistory` em novos tipos (RF-104),
guardando a proposta da IA e o que o paciente efetivamente confirmou na revisão, **mas não a
imagem nem o áudio** (mantém RN-33). Isso fecha a segunda metade de D-08: o nutricionista
passa a ver quanto a IA errou e o que o paciente corrigiu, e pode avaliar essas interações com o
mesmo fluxo de feedback das demais.

### 8.4 Quotas por plano

`User.plan` + tabela `AiUsage` (contagem por dia e por usuário, incluindo a estimativa de
macros, a foto, a descrição e a transcrição, que hoje não são persistidas). Foto e transcrição
são as operações mais caras por chamada e merecem limite próprio. Ao atingir o limite a API responde `429` com corpo que
explica o limite e quando ele renova. É a única peça do modelo de negócio que a arquitetura
precisa prever agora.

### 8.5 Cache de estimativa de macros

Tabela `FoodMacroCache` indexada por nome normalizado e peso. Válido porque o prompt de macros
(`foodMacroSystem`) **não recebe** o perfil do usuário; a resposta é factual e reutilizável.
Reduz custo e latência da operação mais frequente. Sem Redis.

### 8.6 O que foi descartado

- **Resumo de consulta assíncrono** (fila + *worker*): é operação do nutricionista no Web,
  síncrona, com degradação já especificada (RF-67). Assíncrono exigiria *polling* ou WebSocket.
  Fica como futuro.
- **SDK de IA no cliente**: exporia a chave no pacote do app, eliminaria quota, auditoria e as
  salvaguardas de RN-17.

```mermaid
sequenceDiagram
  autonumber
  participant App
  participant API as API /ai/food/replace
  participant Quota as AiUsage
  participant LLM as LLMProvider (OpenAI)
  participant Hist as UserAiHistory

  App->>API: POST { food, reason } (Bearer)
  API->>Quota: consumo do dia < limite do plano?
  alt limite atingido
    API-->>App: 429 { code: "ai_quota_exceeded", renews_at }
  else dentro do limite
    API->>API: monta contexto pseudonimizado (buildUserProfile) + prompt v2
    API->>LLM: Complete(json_schema strict, max_tokens 800, timeout)
    LLM-->>API: JSON válido pelo esquema + usage
    API->>Hist: grava input, contexto, output, model, prompt_version, tokens, latency_ms
    API->>Quota: incrementa operações e tokens
    API-->>App: 200 { replacements[3], explanation }
  end
```

---

## 9. Notificações e e-mail

| Canal | Tecnologia | Eventos | Observações |
|---|---|---|---|
| Push | **Firebase Cloud Messaging** (HTTP v1, conta de serviço) | Convite recebido; mensagem nova no chat ou feedback do nutricionista sobre uma interação de IA | Cobre Android e iOS (via APNs). Amazon SNS Mobile Push foi descartado por ser camada adicional sem benefício. Tabela `DeviceToken`; tokens `UNREGISTERED` são removidos |
| Lembretes | `@capacitor/local-notifications` | Lembrete de registro de refeição por horário | Agendado no dispositivo; funciona offline; sem servidor |
| E-mail | **Amazon SES** | Recuperação de senha; convite para quem ainda não tem conta (evolução de RF-44) | Domínio verificado; saída da *sandbox* do SES exige solicitação |

Fluxo do push: o nutricionista envia uma mensagem no chat (RF-81) ou grava o feedback (RF-70)
→ o handler consulta os `DeviceToken` do paciente → envia via FCM → o app, ao abrir pela
notificação, navega para o chat (RF-74), que marca tudo como lido (RF-75). Hoje, sem push, o
chat aberto se atualiza em tempo real por SSE (RF-85), e o *badge* da tela principal (RF-73)
é recalculado a cada carga dela; esse cálculo permanece como fallback. O envio do push pode
sair do mesmo ponto em que o handler publica no hub do chat.

O hub do chat (`api/chat/hub.go`) é um pub/sub **em memória**, por par e por nutricionista (indicadores da lista de pacientes): basta enquanto a API
roda em uma instância. Com mais de uma réplica, uma mensagem gravada numa instância não avisa
quem está conectado à outra; o hub passa a ser **Redis pub/sub** (ElastiCache), sem mudar
quem publica nem quem assina — mesmo critério do *rate limit* em memória (seção 14).

Custos ocultos: **Apple Developer Program** (US$ 99/ano) e chave APNs para push em iOS;
projeto Firebase gratuito para Android. *Deep links* do convite (Universal Links / App Links)
ficam como futuro; hoje o convite aparece na inicialização do app (RF-45).

---

## 10. Infraestrutura AWS

### 10.1 Pré-requisito do app: API em domínio próprio com TLS

iOS (App Transport Security) e Android (bloqueio de texto claro) exigem HTTPS. A API precisa
responder em `https://api.<domínio>` com certificado válido. Na fase 1 isso é resolvido no EC2
atual com **Caddy** (TLS automático via Let's Encrypt) na frente do container; no alvo, o App
Runner entrega TLS por padrão.

### 10.2 Fase 1 (econômica) e alvo

```mermaid
flowchart LR
  subgraph F1["Fase 1 — EC2 atual"]
    R53a["Route 53<br/>api.dominio"] --> Caddy["Caddy (TLS)"]
    Caddy --> C1["Container API<br/>imagem por SHA<br/>docker compose"]
    C1 --> RDS1[("RDS MySQL t4g.micro")]
    C1 -.-> SSM1["SSM Parameter Store"]
  end
  subgraph ALVO["Alvo — App Runner"]
    R53b["Route 53<br/>api.dominio"] --> AR["App Runner<br/>0,25 vCPU / 0,5 GB<br/>TLS incluído, /healthz"]
    AR --> RDS2[("RDS MySQL<br/>KMS, backup 7 d, PITR")]
    AR -.-> SSM2["SSM Parameter Store"]
    AR -.-> CW["CloudWatch Logs + alarmes"]
    AR --> SES["SES"]
    ECR["ECR<br/>imagem por SHA"] -.-> AR
  end
  subgraph WEB["Comum"]
    CF["CloudFront (+ WAF opcional)"] --> S3["S3: SPA Web,<br/>privacidade, exclusão de conta"]
  end
```

| Componente | Fase 1 | Alvo | Justificativa |
|---|---|---|---|
| Computação da API | EC2 atual + Caddy | **App Runner** (0,25 vCPU / 0,5 GB, escala a 1) | TLS incluído, sem balanceador dedicado, deploy por imagem |
| Alternativa | — | ECS Fargate + ALB (+ NAT se VPC privada) | Só se houver necessidade de rede privada; ALB e NAT dobram o custo |
| Banco | **RDS MySQL** (sai do host) | RDS MySQL, criptografia KMS, backup automático 7 dias, PITR, sem Multi-AZ | Elimina backup manual (guidelines-database §12); Multi-AZ descartado por custo |
| Segredos | SSM Parameter Store (SecureString) | idem | Gratuito; substitui `.env` e `/etc/environment`; Secrets Manager descartado pelo custo por segredo |
| Estáticos | S3 + CloudFront | idem, + páginas públicas exigidas pelas lojas; WAF opcional | Já existe |
| Observabilidade | Logs do container | CloudWatch Logs + alarmes (5xx, latência, `/readyz`) | Suficiente para o porte |
| Cache/fila | — | — (ElastiCache e SQS fora do alvo) | Só com escala horizontal |
| DNS | Route 53 | idem | |
| Região | `sa-east-1` | idem | Latência e LGPD; OpenAI permanece fora do país (transferência internacional documentada) |

### 10.3 Ordem de grandeza de custo mensal

Estimativas com preços públicos de setembro de 2026 para `sa-east-1`, que costuma ser 30 a 50 %
mais cara que `us-east-1`; servem para comparar opções, não como orçamento.

| Opção | Componentes principais | Faixa estimada (US$/mês) |
|---|---|---|
| Atual | EC2 pequeno com MySQL no host, S3/CloudFront | 25 – 40 |
| Fase 1 | EC2 + Caddy, RDS t4g.micro, S3/CloudFront, SSM | 50 – 70 |
| Alvo | App Runner mínimo, RDS t4g.micro, S3/CloudFront, SSM, CloudWatch, SES | 40 – 70 |
| Alternativa | Fargate 0,25 vCPU + ALB + NAT, RDS, S3/CloudFront | 100 – 150 |

Fora da AWS: Apple Developer Program (US$ 99/ano), Google Play Console (US$ 25 uma vez),
consumo de tokens da OpenAI (variável; a seção 8.3 permite medi-lo).

---

## 11. CI/CD e qualidade

### 11.1 Pipeline

| Gatilho | Passos | Substitui |
|---|---|---|
| Pull request | `go vet`, `golangci-lint`, `go test ./...` com MySQL como *service container*; `ng lint`, `ng test` (Vitest, headless) | Nada roda hoje (D-13) |
| Push em `main` (API) | Build multi-stage (`golang:1.24-alpine` → `distroless/static`, ~15 MB); tag **`sha-<commit>`** e `latest`; push no ECR; deploy no App Runner (ou `docker compose -f docker-compose.prod.yml up -d` com tag pinada na fase 1); verificação de `/readyz` | `latest` único, `prune -a` em produção, `docker run` manual |
| Push em `main` (Web) | `npm ci`, lint, testes, build, `aws s3 sync --delete` **sem** `s3 rm` prévio, invalidação do CloudFront | Janela de indisponibilidade |
| Tag de release (app) | **Android**: build do AAB assinado com *keystore* em segredo do GitHub, upload para Play Internal Testing; **iOS**: build manual no Xcode e envio ao TestFlight via Transporter | Fastlane iOS e *runner* macOS ficam como evolução (minutos macOS custam 10× e *code signing* automatizado é um projeto à parte) |

Rollback = trocar a tag da imagem. Versão do Go alinhada em `go.mod` e Dockerfile.

### 11.2 Testes

| Camada | Hoje | Alvo |
|---|---|---|
| Unitário frontend | Karma + Jasmine, 12 specs (3 reais) | **Vitest** (padrão do Angular 21); cobrir `UserMealStore`, `AppContext`, guards, interceptor com *refresh*, `UserDataCalculatorService` |
| E2E Web | — | **Playwright**, um fluxo *smoke*: login → registrar alimento → ver totais |
| Backend | 4 arquivos contra MySQL real (skip sem DB) | Mesmos testes rodando no CI com MySQL em container; novos testes para auth (Bearer, refresh, reuso), rate limit, quota |
| E2E mobile | — | Maestro ou Appium como futuro; validação em dispositivo físico é obrigatória para push e Keychain |

---

## 12. Segurança, LGPD e conformidade com as lojas

### 12.1 Bases legais e consentimento

- Dados de saúde são **dados pessoais sensíveis** (LGPD, art. 5º, II). Base legal: consentimento
  específico e destacado (art. 11, I). Tabela `Consent` registra versão dos termos, data e IP;
  tela de consentimento no primeiro uso; política de privacidade acessível no app e em URL
  pública.
- **Menores.** RN-03 permite cadastro a partir de 14 anos; o art. 14 exige consentimento de um
  dos pais ou responsável para menores de 18 no tratamento de dados sensíveis. Decisão de
  projeto: **elevar a idade mínima para 18** no escopo do TCC (o fluxo de consentimento
  parental fica como evolução). Deve constar no artigo.
- **Direitos do titular** (art. 18): exclusão já existe (RF-09); adicionar exportação em JSON
  (RF-99).

### 12.2 Minimização e transferência internacional

- `buildUserProfile` já envia à IA apenas idade, peso, altura, gênero, nível de atividade,
  objetivo, meta calórica, alergias e país; **não envia nome nem e-mail**. Documentar como
  controle existente; `prompt_version` passa a provar o que foi enviado.
- No registro por foto, texto e voz, a IA recebe **só a mídia ou a descrição**, sem o perfil
  (RNF-52), e a imagem e o áudio não são armazenados (RN-33). Mesmo assim, a foto de um prato
  e a voz do paciente são dados pessoais (a voz é potencialmente biométrica): o envio ao
  provedor deve constar na política de privacidade, e o consentimento de dados de saúde
  (12.1) deve citá-los explicitamente.
- A OpenAI processa dados fora do Brasil: transferência internacional (art. 33) a declarar na
  política de privacidade. `LLMProvider` mantém aberta a troca por provedor no país.

### 12.3 Exclusão de conta × prontuário do nutricionista

Hoje a exclusão do usuário apaga `Consultation` em cascata. A consulta é registro profissional,
sujeito à guarda de prontuário exigida pelo Conselho Federal de Nutricionistas, e o art. 16, I
da LGPD permite retenção para cumprimento de obrigação legal. Proposta: **anonimizar** `User`
(nome, e-mail, data de nascimento) e preservar `Consultation` sem vínculo identificável
(RF-102). É um ponto de discussão ética relevante para o artigo.

### 12.4 Requisitos das lojas

| Exigência | Fonte | Como atender |
|---|---|---|
| Política de privacidade pública | Apple e Google | Página estática no S3/CloudFront |
| Exclusão de conta dentro do app **e** por URL pública | Apple 5.1.1(v); política de exclusão de conta do Google Play | RF-09 já cobre o app; página pública com fluxo de solicitação |
| Formulários de dados | *App Privacy* (Apple), *Data Safety* (Google) | Preencher com base em `especificacao-requisitos.md` e neste documento |
| Declaração de app de saúde | Google Play (categoria saúde) | Declaração e classificação etária coerentes |
| Sem publicidade com dados de saúde | Apple 5.1.3 | Não exibir anúncios no app (seção 2.3) |
| Aviso de que a IA não substitui o profissional | Boa prática; reforça RN-17 | Disclaimer no primeiro uso e acessível permanentemente |

### 12.5 Higiene de segredos e logs

- Remover `api/.env` do repositório **e do histórico**, e **rotacionar** `JWT_SECRET`,
  `OPENAI_KEY` e a senha do banco. Remover não basta: os valores permanecem em commits antigos.
- Segredos lidos do SSM Parameter Store na inicialização; nenhum `--env-file`.
- Logs sem PII nem dados de saúde. O `maxErrorBody` atual limita o tamanho do corpo de erro da
  OpenAI, não o conteúdo; o contexto do usuário não deve ir para log.
- Refresh tokens expirados são purgados após 30 dias; política de retenção do histórico de IA
  declarada na política de privacidade.

---

## 13. Requisitos introduzidos pela arquitetura alvo

Numeração contínua a [`especificacao-requisitos.md`](especificacao-requisitos.md)
(último RF-49, RNF-51, RE-10). Prioridade: **E** essencial, **I** importante, **D** desejável.
Todos são **propostos**, não implementados.

### 13.1 Requisitos funcionais

| ID | Requisito | Prior. | Decisão arquitetural |
|---|---|:---:|---|
| **RF-89** | O login a partir do cliente móvel deve retornar um par de tokens (acesso de curta duração e *refresh*) no corpo da resposta, em vez de cookie. | E | Auth Bearer (6.2) |
| **RF-90** | O endpoint `/auth/refresh` deve emitir um novo par de tokens, rotacionando o *refresh* e invalidando o anterior. | E | Refresh rotativo (6.2) |
| **RF-91** | O logout deve revogar o *refresh token* do dispositivo; o usuário deve poder encerrar todas as sessões, revogando a família. | E | Tabela `RefreshToken` (6.5) |
| **RF-92** | O sistema deve permitir recuperação de senha por e-mail, com token de uso único e validade de 1 hora. | E | SES (9); exigência de loja (6.4) |
| **RF-93** | O app deve registrar e atualizar o token de push do dispositivo e removê-lo no logout. | I | FCM, `DeviceToken` (9) |
| **RF-94** | O sistema deve enviar notificação push ao paciente ao receber convite e ao receber mensagem ou feedback do nutricionista no chat. | I | FCM (9) |
| **RF-95** | O app deve permitir configurar lembretes locais de registro de refeição por horário. | D | Local notifications (9) |
| **RF-96** | O app deve detectar ausência de rede, sinalizá-la ao usuário, desabilitar ações dependentes de IA e manter a leitura do último dia carregado. | I | Plugin Network (5.2) |
| **RF-97** | A API deve expor a versão mínima suportada do app; o app deve exigir atualização quando estiver abaixo dela. | E | `/v1/meta` (7) |
| **RF-98** | O cadastro deve registrar consentimento explícito (versão dos termos e data) para tratamento de dados de saúde, e a política de privacidade deve ser acessível no app e por URL pública. | E | `Consent`; LGPD e lojas (12) |
| **RF-99** | O usuário deve poder exportar seus dados em formato legível por máquina (JSON). | D | LGPD art. 18 (12.1) |
| **RF-100** | O sistema deve aplicar quota de operações de IA por plano, retornando erro específico ao atingir o limite. | I | `AiUsage` (8.4) |
| **RF-101** | O cliente deve informar seu fuso horário e data local; o servidor deve usá-los em lugar do deslocamento fixo. | E | Correção de RN-19 (7) |
| **RF-102** | A exclusão de conta deve anonimizar o paciente e preservar as consultas como registro profissional, em vez de excluí-las em cascata. | I | LGPD art. 16 (12.3) |
| **RF-103** | O app deve tratar o botão voltar do Android como navegação do roteador, encerrando o app apenas na rota raiz. | E | Plugin App (5.2) |
| **RF-104** | O sistema deve gravar no histórico de IA as interações de registro por foto, texto e voz — a proposta da IA e o que o paciente confirmou —, sem armazenar a imagem nem o áudio, tornando-as auditáveis e avaliáveis pelo nutricionista. *Implementado em 11/2026 (migration 011).* | I | `UserAiHistory`, novos tipos (8.3) |

Os requisitos funcionais implementados, RF-01 a RF-88, estão em
[`especificacao-requisitos.md`](especificacao-requisitos.md); vários deles vieram depois desta
proposta (registro por foto, texto e voz, tags de refeição e histórico de refeições visto pelo
nutricionista). A numeração foi revista em 12/2026 (ver o Apêndice A daquele documento).

### 13.2 Requisitos não funcionais

| ID | Requisito | Decisão arquitetural |
|---|---|---|
| **RNF-53** | Token de acesso com validade ≤ 15 min; *refresh* ≤ 30 dias, rotativo, com detecção de reuso e revogação em família; apenas o hash é armazenado. | 6.2 |
| **RNF-54** | No app, o *refresh token* é armazenado exclusivamente em Keychain (iOS) ou Android Keystore; nunca em Preferences, localStorage ou IndexedDB. | 5.2 |
| **RNF-55** | Toda comunicação em HTTPS com certificado válido; API em domínio próprio; HSTS habilitado. | 10.1 |
| **RNF-56** | CORS com lista explícita de origens, incluindo `capacitor://localhost` e `https://localhost`; requisições Bearer sem credenciais de cookie. | 7 |
| **RNF-57** | *Cold start* do app ≤ 3 s até a tela interativa em Android intermediário (referência: 4 GB de RAM). | 5.4 |
| **RNF-58** | Bundle inicial Web ≤ 1 MB; build do app sem o código do perfil nutricionista. | 5.1, 5.4 |
| **RNF-59** | Pacote do app ≤ 30 MB (AAB / IPA). | 5.2 |
| **RNF-60** | Versões mínimas de sistema conforme a versão do Capacitor adotada (fixada em `package.json`). | 5.2 |
| **RNF-61** | Conformidade com as lojas: política de privacidade pública, exclusão de conta no app e por URL, formulários *Data Safety* / *App Privacy*, declaração de app de saúde, ausência de publicidade baseada em dados de saúde. | 12.4 |
| **RNF-62** | Aviso de que a IA não substitui o nutricionista exibido no primeiro uso e acessível permanentemente. | 12.4; reforça RN-17 |
| **RNF-63** | *Rate limiting*: login por IP e por e-mail; `/ai/*` por usuário. | 7 |
| **RNF-64** | Endpoints `/healthz` e `/readyz`; deploy com imagem identificada por SHA; rollback em ≤ 5 min. | 7, 11.1 |
| **RNF-65** | Logs estruturados em JSON com `request_id`, sem PII nem dados de saúde. | 7, 12.5 |
| **RNF-66** | Segredos fora do repositório (SSM Parameter Store), rotacionados; `.env` removido do histórico. | 10.2, 12.5 |
| **RNF-67** | Banco com criptografia em repouso, backup automático ≥ 7 dias e recuperação pontual (PITR). | 10.2 |
| **RNF-68** | Cada interação de IA registra modelo, versão do prompt, tokens de entrada e saída e latência. *Implementado em 12/2026 (migration 012) e incorporado ao RNF-42 da especificação.* | 8.3 |
| **RNF-69** | Dados enviados ao provedor de IA limitados ao perfil nutricional pseudonimizado; transferência internacional documentada. | 12.2 |
| **RNF-70** | Retenção: *refresh tokens* expirados purgados após 30 dias; histórico de IA conforme política declarada. | 12.5 |
| **RNF-71** | Compatibilidade retroativa da API `/v1` com as versões do app publicadas nos últimos N meses, definidos em `min_app_version`. | 7 |
| **RNF-72** | Timeout do cliente móvel maior que o do servidor; tentativas automáticas apenas em leituras idempotentes. | 7 |
| **RNF-73** | Acessibilidade no app: alvos de toque ≥ 44 pt, *safe areas* respeitadas, fluxos principais operáveis com TalkBack e VoiceOver. | 5.2 |
| **RNF-74** | CI obrigatório com lint e testes em todo pull request, frontend e API. | 11.1 |
| **RNF-75** | Cadastro apenas para maiores de 18 anos, ou fluxo de consentimento de responsável para menores. | 12.1 |
| **RNF-76** | Rolagem da lista de refeições do dia com ≥ 90 % dos quadros renderizados em até 16,7 ms (60 fps) no mesmo aparelho de referência do RNF-57. | 14.1 |
| **RNF-77** | O app declara as permissões de câmera, galeria e microfone com texto de finalidade em português (`Info.plist` e `AndroidManifest.xml`); negar uma permissão não bloqueia os demais modos de registro. | 5.2 |

Os requisitos não funcionais implementados, RNF-01 a RNF-52, estão em [`especificacao-requisitos.md`](especificacao-requisitos.md).

### 13.3 Restrições

| ID | Restrição |
|---|---|
| **RE-11** | Capacitor (versão fixada) como ponte nativa; sem Ionic Framework. |
| **RE-12** | Firebase Cloud Messaging como provedor de push. |
| **RE-13** | Infraestrutura AWS na região `sa-east-1`. |
| **RE-14** | Provedor de IA processa dados fora do país (transferência internacional). |

Ao implementar, **RE-06** ("autenticação exclusivamente por cookie") e **RE-09** ("não há
aplicativo nativo") de `especificacao-requisitos.md` devem ser atualizadas.

---

## 14. Decisões arquiteturais e alternativas descartadas

### 14.1 Stack dos clientes: Web do nutricionista e app do paciente

**Regra da decisão.** O código Angular já existente **não entra como critério**. Reaproveitar
o que já foi feito é custo afundado: explica por que a transição é barata, mas não prova que a
tecnologia é adequada. A escolha foi feita em três etapas. Primeiro, filtros eliminatórios
derivados de requisitos obrigatórios. Depois, uma matriz ponderada entre as opções que
passaram. Por fim, a hipótese resultante é validada por medição em dispositivo físico.

#### 14.1.1 Perfil de requisitos do app do paciente

O aplicativo registra refeições, exibe o plano alimentar e os totais de macronutrientes, chama
a IA pelo backend (requisições HTTP de 15 s a 45 s, conforme a operação) e recebe
notificações. É uma interface de formulários, listas e cartões de dados. Os recursos de
dispositivo exigidos são câmera e microfone (RF-76, RF-78, **já implementados** com APIs Web
padrão), push (RF-93, RF-94), notificação local e armazenamento seguro em Keychain/Keystore
(RNF-54).

A câmera e o microfone mostram o padrão do produto: a captura é **pontual** (uma foto, até 60 s
de áudio) e o processamento acontece **no servidor**. O dispositivo só coleta a mídia, sem
reconhecimento local nem processamento contínuo.

Ficam **fora do escopo** os fatores que normalmente obrigam a usar UI nativa: animações e
gestos complexos, processamento contínuo em segundo plano, sincronização contínua com
sensores ou *wearables*, realidade aumentada e visão computacional em tempo real no
dispositivo. A seção 14.1.5 registra o que acontece se esse perfil mudar.

#### 14.1.2 Filtros eliminatórios

| Filtro | Requisito de origem | Opção eliminada | Motivo |
|---|---|---|---|
| **F1.** Push confiável e armazenamento seguro de credenciais em iOS e Android | RF-93, RF-94, RNF-54 | **PWA instalável** | No iOS o push só funciona depois de "Adicionar à Tela de Início"; não há acesso a Keychain/Keystore; o app fica fora das lojas, o que reduz a credibilidade diante de um paciente indicado pelo nutricionista |
| **F2.** Web do nutricionista com bundle inicial ≤ 1 MB e comportamento padrão de navegador (busca, seleção de texto, leitor de tela) | RNF-58 | **Flutter como cliente único (app + Web)** | O Flutter Web desenha a interface em *canvas* (CanvasKit/Skwasm em WebAssembly). Busca do navegador, seleção de texto e leitores de tela dependem de uma árvore de semântica paralela. O *runtime* de renderização consome sozinho o orçamento de 1 MB do RNF-58 (verificável com `flutter build web --release`). As telas do nutricionista são densas e de uso diário: lista de pacientes, consultas e histórico de refeições |

O filtro F2 elimina o Flutter **só como cliente único**. Um app Flutter com o Web mantido em
Angular continua na disputa (opção C abaixo).

#### 14.1.3 Matriz de decisão ponderada

Opções que passaram pelos filtros. Em todas, o Web do nutricionista é uma SPA Angular. Por
isso, "qualidade do Web" deixou de diferenciar as opções e não aparece como critério.

| Opção | App do paciente | Web do nutricionista |
|---|---|---|
| **A** | Angular + Capacitor | Angular (mesmo código) |
| **C** | Flutter (Dart) | Angular |
| **D** | React Native / Expo (TypeScript) | Angular |
| **E** | Kotlin/Compose Multiplatform | Angular |
| **F** | Swift (iOS) + Kotlin (Android) | Angular |

**Critérios e pesos**

| Critério | Peso | O que mede | Por que esse peso |
|---|---|---|---|
| **K1.** Consistência de domínio entre Web e app | 25 | Se as regras e a apresentação dos dados de saúde ficam num único código | Nutricionista e paciente discutem os mesmos números. Um total de macros calculado de um jeito no app e de outro no Web é um erro de comunicação clínica, não só de interface. Hoje `UserMealStore` (totais do dia), `FoodCardComponent`, `NutrientItemComponent`, `AiInteractionCardComponent` e `PersonalDataCardComponent` já são usados pelos dois perfis (`user/user-day`, `nutritionist/patient-meal-history`, `nutritionist/patient-detail`) |
| **K2.** Custo de manutenção | 25 | Número de códigos-base e de linguagens de cliente a evoluir, testar e publicar | Restrição de equipe de uma pessoa (seção 2.2). Manutenibilidade é atributo de qualidade da ISO/IEC 25010 |
| **K3.** UX e desempenho no mobile | 20 | Fluidez, *cold start* e sensação de app nativo | RNF-57, RNF-73, RNF-76. Pesa menos que K1 e K2 porque o perfil de interface (14.1.1) não exige desempenho gráfico |
| **K4.** Acesso a recursos nativos exigidos | 15 | Push, notificação local, Keychain/Keystore, câmera, microfone | RF-93, RF-94, RF-76, RF-78, RNF-54 |
| **K5.** Maturidade e risco tecnológico | 15 | Estabilidade do ecossistema, suporte das lojas, longevidade | Mitiga o risco de a ferramenta ser descontinuada ou mudar radicalmente durante a vida do produto |

**Notas (1 a 5)**

| Opção | K1 (25) | K2 (25) | K3 (20) | K4 (15) | K5 (15) | **Nota ponderada** |
|---|:-:|:-:|:-:|:-:|:-:|:-:|
| **A. Angular + Capacitor** | 5 | 5 | 3 | 4 | 4 | **4,30** |
| D. React Native + Angular | 3 | 3 | 4 | 5 | 5 | 3,80 |
| C. Flutter + Angular | 2 | 2 | 5 | 5 | 5 | 3,50 |
| E. Kotlin/Compose Multiplatform + Angular | 2 | 2 | 5 | 5 | 3 | 3,20 |
| F. Nativo + Angular | 1 | 1 | 5 | 5 | 5 | 3,00 |

Justificativa das notas que decidem o resultado:

- **A em K3 = 3.** A interface roda numa WebView: não tem transições nativas nem
  *pull-to-refresh*, e o *cold start* é maior. As notas das alternativas em K3 foram dadas
  com generosidade de propósito, para a matriz não favorecer a opção escolhida.
- **A em K4 = 4.** Câmera e microfone já funcionam com APIs Web padrão e exigem na WebView
  apenas a declaração de permissões (5.2). Os plugins oficiais cobrem push, notificação local
  e rede. Só o Keychain/Keystore depende de plugin da comunidade, por isso a nota não é 5.
- **D em K1 e K2 = 3.** React Native usa TypeScript e permite extrair a lógica pura (cálculo
  calórico, totais) para um pacote comum. Os componentes visuais, porém, teriam de ser
  reescritos, e seriam dois frameworks de UI para manter.
- **C, E e F em K1 e K2 ≤ 2.** Linguagem de cliente diferente do Web (Dart, Kotlin ou
  Swift + Kotlin). As regras de domínio ficariam duplicadas e a paridade entre as
  implementações dependeria de disciplina e de testes cruzados.
- **Em C, D, E e F, a captura de mídia seria refeita.** Redução da imagem, escolha do formato
  de áudio por plataforma, limite de gravação e liberação do microfone (RNF-35) teriam de ser
  reimplementados com plugins nativos. A revisão antes de gravar (RF-79) também teria de ser
  refeita, e com ela as regras de lote. É o exemplo mais concreto do custo medido por K1 e K2.
- **E em K5 = 3.** O Compose Multiplatform para iOS é o componente mais recente entre as
  opções avaliadas.

#### 14.1.4 Análise de sensibilidade

Uma escolha só se sustenta se não depender de pesos ajustados a dedo. Três variações foram
testadas:

| Cenário | A | D | C | Vencedora |
|---|:-:|:-:|:-:|---|
| Pesos da tabela acima | 4,30 | 3,80 | 3,50 | A |
| Todos os critérios com o mesmo peso (20) | 4,20 | 4,00 | 3,80 | A |
| Peso de K3 (UX mobile) dobrado, de 20 para 40 | 4,08 | 3,83 | 3,75 | A |

Pontos de virada, mantendo as demais proporções:

- **A deixa de vencer quando K1 + K2 caem abaixo de ~34 % do peso total** (na tabela acima
  eles somam 50 %). Abaixo disso, React Native e depois Flutter passam à frente.
- **Flutter só vence se K3 subir de 20 para ~61**, ou seja, se a UX mobile valer sozinha mais
  que consistência e manutenção somadas.

Conclusão: a escolha do Capacitor depende de uma premissa explícita, a de que **consistência
de domínio e custo de manutenção importam mais que a UX nativa**. Essa premissa vem do perfil
do produto (14.1.1) e da restrição de equipe (2.2), e não do código já existente.

#### 14.1.5 Quando a decisão deve ser revista

A premissa acima deixa de valer, e a decisão deve ser refeita, se ocorrer um destes casos:

- O produto passar a ser um app de consumo centrado no mobile, sem o nutricionista como eixo.
- Entrarem no escopo recursos da lista "fora do escopo" de 14.1.1, por exemplo sincronização
  contínua com HealthKit ou Health Connect, ou visão computacional em tempo real.
- A equipe crescer a ponto de manter dois códigos-base sem prejuízo de cronograma.
- A validação de 14.1.6 reprovar a WebView.

**Plano de saída.** A alternativa seguinte na matriz é o React Native (D). Como é TypeScript,
permite levar os serviços de domínio (`UserDataCalculatorService`, lógica de totais do
`UserMealStore`) quase sem alteração. Por isso a fase 2 deve manter essa lógica em classes TS
puras, sem dependência de Angular nos cálculos.

#### 14.1.6 Validação por medição

A decisão é tratada como hipótese: *uma WebView com Angular atende aos requisitos de
desempenho do app do paciente*. Ela é testada no fim da fase 2 (seção 15), antes de investir
nas fases 3 e 4.

| Métrica | Meta | Instrumento | Procedimento |
|---|---|---|---|
| *Cold start* até tela interativa | ≤ 3 s (RNF-57) | `performance.mark` no primeiro render de `user-day`, registrado no log, mais `adb shell am start -W` como referência do primeiro quadro | 10 execuções a frio (`am force-stop` entre elas); reportar mediana e p90 |
| Fluidez de rolagem | ≥ 90 % dos quadros em até 16,7 ms (RNF-76) | Chrome DevTools remoto (`chrome://inspect`), painel Performance | Rolar a lista de um dia com 6 refeições e 30 alimentos; 3 gravações |
| Tamanho do pacote | ≤ 30 MB (RNF-59) | Saída do build AAB / IPA | Build de release |
| Memória em uso | Registrar (sem meta) | `adb shell dumpsys meminfo <pacote>` (PSS) | Após abrir o dia, o perfil e uma interação de IA |

- **Aparelho de referência:** Android intermediário com 4 GB de RAM (RNF-57). Se houver
  iPhone disponível, repetir *cold start* e rolagem com o Xcode Instruments.
- **Critério:** se *cold start* ou fluidez reprovarem **depois** das otimizações da seção 5.4
  previstas para a fase 2 (lazy loading por perfil, bundle sem o código do nutricionista),
  antecipa-se a migração *zoneless* da fase 5 e mede-se de novo. Se ainda reprovar, a decisão é
  reaberta conforme 14.1.5.
- **Uso no artigo:** os valores medidos vão para a seção de Resultados. A banca vê a escolha
  confirmada por dado, não só por argumento.

#### 14.1.7 Consequências aceitas

- UX de WebView: sem transições nativas nem *pull-to-refresh* (limitação registrada em 5.2).
- Risco de a App Store rejeitar o app como "site empacotado" (diretriz 4.2). Mitigação na
  seção 16.
- A sessão por cookie não funciona na WebView. Isso obriga a adotar Bearer + *refresh* no app
  (seção 6), mudança que qualquer cliente mobile também exigiria.
- Dependência do Capacitor e de plugin de comunidade para Keychain (RE-11). Câmera e microfone
  dependem do suporte da WebView às APIs Web, a validar em dispositivo na fase 2.

### 14.2 Demais decisões

| Decisão | Alternativa | Por que a alternativa foi descartada | Consequência aceita |
|---|---|---|---|
| **Go + Gin** no backend | Node.js / NestJS | Binário estático único (~15 MB em distroless), baixo consumo (roda em instância mínima), concorrência nativa para chamadas de IA de até 15 s; o backend já existe e reescrevê-lo não é objetivo do TCC | Menos "baterias incluídas" (DI, módulos) que o NestJS |
| **Angular + Capacitor** | Flutter, React Native, Kotlin/Compose Multiplatform, nativo, PWA | Ver seção 14.1: filtros eliminatórios, matriz ponderada, análise de sensibilidade e validação por medição | UX de WebView; premissa de que consistência e manutenção pesam mais que UX nativa (14.1.4) |
| Capacitor sem Ionic | Ionic Framework (componentes) | Reescrever a UI Material; Ionic é opcional sobre o Capacitor | — |
| **MySQL 8** mantido | PostgreSQL | Postgres seria a melhor escolha em projeto novo (JSONB para `UserAiHistory`, `RETURNING`, tipos ricos); mantido porque já existe, o RDS suporta ambos ao mesmo custo e a migração não agrega ao objetivo | Reconhecer na defesa que a escolha é de continuidade, não de mérito |
| **IA pelo backend** | SDK no cliente | Chave exposta no APK/IPA, sem quota, sem auditoria (RNF-42/40), sem controle de prompt (RN-17) | Latência adicional de um salto |
| **OpenAI** atrás de `LLMProvider` | Amazon Bedrock / modelo próprio | Bedrock manteria dados na AWS (ponto LGPD), mas disponibilidade em `sa-east-1` e custo/qualidade no MVP não compensam; modelo próprio exige GPU | Transferência internacional a declarar; a interface deixa a porta aberta |
| **REST/JSON** | GraphQL | Telas com uma ou duas chamadas, sem *over-fetching* real; GraphQL dificultaria *rate limit* e quota por operação de IA | — |
| REST/JSON | gRPC / gRPC-Web | WebView exige gRPC-Web e um proxy; ganho de desempenho imperceptível no volume do app | — |
| **Auth própria (JWT)** | Cognito / Firebase Auth | Autenticação com dois papéis já existe; esses serviços adicionam interface hospedada, dependência do fornecedor e mapeamento de papéis | Implementar *refresh* rotativo por conta própria |
| **Cookie no Web + Bearer no app** (Opção A) | Bearer nos dois (Opção B) | Viável e mais simples no servidor; mantida a Opção A porque o cookie HttpOnly é a proteção existente contra XSS e a mudança não é pré-requisito do app | Dois fluxos de sessão a testar |
| **FCM direto** | Amazon SNS Mobile Push | Camada adicional sem benefício; FCM já abstrai o APNs | Dependência do Google/Firebase para push |
| **App Runner** | ECS Fargate + ALB | ALB e NAT dobram o custo sem necessidade; Fargate só com exigência de rede privada | Menos controle de rede |
| **EC2 + Caddy na fase 1** | App Runner desde o início | A infraestrutura atual funciona; TLS é o único bloqueio e o Caddy o resolve em horas | Migração em duas etapas |
| **Rate limit em memória** | Redis / ElastiCache | Uma instância; cache distribuído só faz sentido com mais de uma réplica | Limite por instância |
| **Hub do chat em memória + SSE** | Redis pub/sub; WebSocket; *polling* | Uma instância; o servidor só precisa avisar que a conversa mudou (o cliente recarrega), o que SSE resolve sobre HTTP comum, com reconexão nativa no navegador; *polling* atrasaria a conversa ou multiplicaria requisições | Com mais de uma réplica, o hub vira Redis pub/sub |
| **Vitest** | Karma | Karma está deprecado; Vitest é o executor padrão do Angular 21 | Migração dos specs existentes |
| **Lembretes locais** | Push agendado no servidor (EventBridge) | Lembrete não precisa de servidor e funciona offline | Sem lembretes "inteligentes" a partir de dados do servidor |
| **Migrations com goose** | golang-migrate / AutoMigrate | goose aceita os SQL existentes com `embed.FS` e adiciona tabela de versão; AutoMigrate esconde o DDL que hoje é canônico em `tables.sql` | Passo explícito de migração no deploy |

---

## 15. Roadmap

Cadeia de dependências mínima para o app existir: **TLS em domínio próprio → Bearer + refresh
→ shell Capacitor → (lojas ∥ push)**. Tudo o mais é paralelo e pode ser reduzido sem impedir o
aplicativo.

```mermaid
flowchart LR
  F0["Fase 0<br/>Higiene<br/>segredos, CI, health,<br/>TLS api.dominio, goose"]
  F1["Fase 1<br/>API pronta p/ mobile<br/>/v1, Bearer+refresh,<br/>CORS, SES, rate limit,<br/>LLMProvider, fuso"]
  F2["Fase 2<br/>App shell<br/>lazy por perfil, Capacitor,<br/>interceptor, safe areas"]
  F3["Fase 3<br/>Lojas<br/>privacidade, consentimento,<br/>TestFlight / Internal Testing"]
  F4["Fase 4<br/>Engajamento<br/>FCM, lembretes"]
  F5["Fase 5<br/>Plataforma<br/>service/, OpenAPI, quotas,<br/>App Runner, Vitest, zoneless"]
  F6["Fase 6<br/>Futuro<br/>receitas, deep links,<br/>offline, Bedrock"]
  F0 --> F1 --> F2
  F2 --> F3
  F2 --> F4
  F0 -.-> F5
  F2 --> F6
  M{{"Marco:<br/>app mínimo funcional"}}
  F2 --> M
```

| Fase | Conteúdo | Pré-requisito | Estimativa |
|---|---|---|---|
| **0 — Higiene** | Remover `api/.env` do repositório e do histórico e rotacionar segredos; Dockerfile multi-stage e Go alinhado; imagem por SHA, sem `prune -a`, compose pinado; CI com `go vet`/`go test` (MySQL em container) e `ng lint`/`ng test`; `/healthz` e `/readyz`; `slog` JSON com `request_id`; **domínio `api.<domínio>` com TLS (Caddy)**; migrations com goose | — | 1–2 semanas |
| **1 — API pronta para mobile** | Alias `/api/v1` e `/meta`; Bearer + refresh rotativo, `/auth/refresh`, logout com revogação; CORS multi-origem; recuperação de senha (SES); rate limit em login e `/ai/*`; `LLMProvider`, modelo por configuração, rastreabilidade no histórico, incluindo foto, texto e voz (RF-104); data e fuso do cliente | Fase 0 | 2–3 semanas |
| **2 — App shell** | Rotas lazy por perfil; `app.routes.mobile.ts`, `environment.mobile.ts`, configuração `mobile`; `cap init` Android e iOS; plugins App, StatusBar, SplashScreen, Keyboard, Network, Secure Storage; permissões de câmera, galeria e microfone (RNF-77) e teste da foto e do ditado na WebView; interceptor Bearer com refresh transparente e logout em 401 definitivo; *safe areas*, botão voltar, teclado, banner offline; teste em dispositivo físico; medição da seção 14.1.6 como critério para seguir às fases 3 e 4 | Fase 1 | 2–3 semanas → **marco "app mínimo funcional"** |
| **3 — Prontidão para lojas** | Páginas públicas de privacidade e exclusão; `Consent`; consentimento e disclaimer de IA no primeiro uso; idade mínima 18; ícones e *splash*; *Data Safety* / *App Privacy*; Android AAB → Internal Testing; iOS → TestFlight | Fase 2 | 1–2 semanas (paralela à 4) |
| **4 — Engajamento** | FCM: `DeviceToken`, registro no app, envio em convite, mensagem do chat e feedback; lembretes locais | Fase 2 | 1–2 semanas |
| **5 — Plataforma** | `service/` incremental (auth, meal, ai); envelope de erro; `openapi.yaml`; *structured outputs*; quotas e `AiUsage`; cache de macros; EC2 → App Runner, RDS, SSM, alarmes; Vitest, Playwright, zoneless; anonimização na exclusão | Fase 0 | contínuo; nada bloqueia o app |
| **6 — Futuro** | Receitas, *deep links* de convite, offline com fila idempotente, OpenTelemetry, Bedrock | Fase 2 | fora do TCC |

---

## 16. Riscos e limitações

| Risco | Efeito | Mitigação |
|---|---|---|
| UX de WebView percebida como "site dentro de app" | Avaliação baixa nas lojas; rejeição por "app wrapper" | *Safe areas*, *splash*, botão voltar, teclado e desempenho tratados na fase 2; uso de recursos nativos (câmera, microfone, push, Keychain, notificações locais) diferencia de um simples *wrapper* |
| Dependência da OpenAI (disponibilidade, preço, política) | Recursos de IA indisponíveis ou mais caros | Degradação já especificada (RNF-11); `LLMProvider` permite troca; quotas limitam custo |
| Latência de IA em rede móvel | Espera de vários segundos; abandono | Limite total de ~20 s, feedback visual persistente (RNF-31), cache de macros |
| Custo e burocracia da Apple | Atraso na publicação iOS | Iniciar a conta e o TestFlight cedo; Android primeiro |
| Build de iOS exige macOS com Xcode (o ambiente de desenvolvimento é Windows) | Impossível gerar o IPA localmente | *Runner* macOS na CI (GitHub Actions) ou serviço como Codemagic; se o prazo apertar, demonstrar o Android na defesa e declarar o iOS como suportado pela arquitetura, sem afirmá-lo como publicado |
| Medição da seção 14.1.6 reprova a WebView | Decisão de stack reaberta no meio do cronograma | Medir ao fim da fase 2, antes das fases 3 e 4; lógica de domínio em TS puro para permitir o plano de saída (14.1.5) |
| Revisão das lojas em app de saúde com IA | Rejeição ou exigência de ajustes | Disclaimer, política de privacidade, exclusão de conta e ausência de anúncios prontos antes da submissão (fase 3) |
| Um único desenvolvedor | Cronograma apertado | Fases 3 e 4 paralelas; fase 5 sem bloqueio; escopo do app restrito ao que já existe no Web |
| Segredos expostos no histórico do git | Uso indevido de chave da OpenAI ou do JWT | Rotação imediata na fase 0, antes de qualquer outra mudança |

---

## 17. Trabalhos futuros habilitados pela arquitetura

Os itens abaixo continuam **fora do escopo do TCC**, mas passam a ter caminho técnico claro:

- **Supervisão do registro por foto, texto e voz** (RF-104): gravar a proposta da IA e o que o
  paciente corrigiu, para o nutricionista avaliar e para medir a precisão da IA no artigo.
- **Receitas inteligentes** como nova operação de IA sob a mesma quota e rastreabilidade.
- ***Deep links*** de convite (Universal Links / App Links) para quem ainda não tem conta.
- **Offline com fila de escrita** idempotente (`Idempotency-Key` em `POST /meal/food`) e
  resolução de conflitos.
- **OpenTelemetry** e X-Ray quando houver mais de uma instância.
- **Amazon Bedrock** ou outro provedor no país, se a análise de LGPD exigir.
- **Consentimento parental**, reabrindo o cadastro para 14 a 17 anos.

---

*Documento elaborado a partir da análise do código-fonte do repositório. Última revisão:
outubro de 2026.*
