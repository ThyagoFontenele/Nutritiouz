# Demo Runbook — Nutritiouz MVP

Passo a passo para subir o Nutritiouz do zero e conduzir a apresentação do MVP.
**Branch de referência: `main`** (contém todo o escopo, incluindo consulta com resumo por
IA e histórico de uso de IA do paciente).

---

## 1. Pré-requisitos

- Docker + Docker Compose
- Go 1.23+
- Node.js + Angular CLI (`npm i -g @angular/cli`)
- **Chave da OpenAI válida** (as funções de IA são o diferencial do produto)

---

## 2. Configurar variáveis de ambiente

```bash
cp api/.env.example api/.env
```

Edite `api/.env` e confirme/preencha:

| Variável | Valor para o demo local | Observação |
|---|---|---|
| `DB_HOST` | `localhost` | |
| `DB_PORT` | `3306` | |
| `DB_USER` | `Nutritiouz` | deve bater com o docker-compose |
| `DB_PASS` | `nutritiouz123` | idem |
| `DB_NAME` | `nutritiouz` | idem |
| `JWT_SECRET` | (qualquer segredo longo) | |
| `FRONTEND_ORIGIN` | `http://localhost:4200` | **exato**, sem `/` no fim |
| `OPENAI_KEY` | `sk-...` | **crítico** — sem isso, IA falha |

> ⚠️ **Atenção 1 — nome da variável de IA:** o código lê **`OPENAI_KEY`**
> (`api/ai/client.go`), e **não** `OPENAI_API_KEY`. Se usar o nome errado, todas as
> funções de IA respondem "AI service unavailable".
>
> ⚠️ **Atenção 2 — CORS:** com `AllowCredentials=true`, `FRONTEND_ORIGIN` não pode ser
> `*` e precisa casar exatamente com a URL do frontend, ou o navegador bloqueia o login.

---

## 3. Subir banco (schema + seed automáticos)

```bash
docker-compose up -d
```

Na **primeira** subida (volume vazio), o MySQL executa automaticamente, em ordem:
1. `api/db/tables.sql` → cria as 18 tabelas
2. `api/db/seed.sql` → popula o cenário de demonstração

> Não há `AutoMigrate` no backend nem execução de SQL pela aplicação: a criação das
> tabelas depende exclusivamente destes init-scripts do container.
>
> Banco criado antes dos limites de calorias do nutricionista: aplicar
> `api/db/migrations/005-patient-nutrition-goals.sql` (ou recriar com o comando abaixo, que
> também traz os limites do João no seed). Banco criado antes das anotações das refeições:
> aplicar `api/db/migrations/006-patient-meal-notes.sql` (o seed traz anotações no almoço e
> no jantar do João). Banco criado antes das substituições de alimentos: aplicar
> `api/db/migrations/007-patient-food-substitutions.sql` (o seed liga a salada com atum ao
> prato do almoço e ao do jantar do João). Banco criado antes do chat: aplicar
> `api/db/migrations/008-chat-messages.sql` (o seed traz 4 mensagens entre a Dra. Ana e o João,
> com a última de cada lado não lida). Banco criado antes das notificações do nutricionista:
> aplicar `api/db/migrations/009-ai-history-seen.sql` (coluna nova em `NutritionistPatient`; o
> seed não a preenche, então todo o histórico de IA do João começa como não visto).

**Para recriar/re-semear** (ex.: rodou o demo e quer estado limpo):

```bash
docker-compose down -v && docker-compose up -d
```

Conferir que subiu:

```bash
docker exec -it nutritiouz_db mysql -uNutritiouz -pnutritiouz123 nutritiouz \
  -e "SELECT (SELECT COUNT(*) FROM User) AS users, (SELECT COUNT(*) FROM Consultation) AS consultas, (SELECT COUNT(*) FROM UserAiHistory) AS ia;"
```

---

## 4. Subir backend

```bash
cd api
go run main.go        # escuta em :8080
```

Sem erros de conexão/env = pronto.

---

## 5. Subir frontend

```bash
cd frontend
npm install           # primeira vez
ng serve              # http://localhost:4200
```

---

## 6. Credenciais do seed

Senha de **todos**: definida no seed (`seed.sql`, variável `@pwd`).

| Papel | E-mail | Para demonstrar |
|---|---|---|
| Nutricionista | `nutri@demo.com` | lista de pacientes, prescrição, histórico de IA, consultas, chat |
| Paciente (com dados) | `joao@demo.com` | diário, dashboard 7/30 dias, funções de IA, chat |
| Paciente (vazio) | `maria@demo.com` | lista de pacientes não-vazia |
| Usuário (não vinculado) | `carlos@demo.com` | aceitar convite pendente ao vivo |

---

## 7. Roteiro de apresentação

### Fluxo do usuário/paciente (login: `joao@demo.com`)
1. **Diário do dia** — refeições já registradas (café/almoço/jantar), anel de calorias e macros.
   O João tem limites do nutricionista no seed nas quatro refeições (450 + 750 + 200 + 600):
   o anel vai até **2000 kcal** (limite de calorias do dia, a soma delas), cada macro aparece
   como "Xg / Yg" e cada refeição mostra "X / Y kcal" no cabeçalho — o Lanche aparece mesmo
   sem nada registrado, porque tem limite. O almoço e o jantar têm o ícone de nota: tocar nele
   abre a anotação do nutricionista de como montar a refeição ("100g de proteína; 60g de arroz
   ou macarrão; 50g de feijão...").
   O prato do almoço e o do jantar têm o botão de substituir (setas) no próprio cartão: tocar
   no do almoço abre a janela "Substituir" com o nome do prato e a **Salada com atum**, a opção que o
   nutricionista liberou; escolher e confirmar troca o prato na refeição, com as mesmas
   porções, e o anel acompanha.
2. **Adicionar alimento** — buscar um alimento e usar **IA → cálculo de macros** (`/ai/food/macro`).
3. **Funções de IA** (botão IA):
   - **Sugestão** do melhor alimento (`/ai/food/suggestion`)
   - **Substituição** de um alimento (`/ai/food/replace`)
   - **Equivalência calórica** (`/ai/food/swap`)
4. **Registro por foto** (botão IA → *Registrar por foto* → *Tirar foto* ou *Escolher da
   galeria*) — fotografar um prato; a IA
   separa os alimentos com peso e macros. Na revisão, escolher a refeição, ajustar um peso,
   remover um item e salvar. Leve uma foto de prato já salva na galeria como plano B.
5. **Registro por texto e voz** (botão IA → *Descrever refeição*) — ditar *"almocei arroz, feijão e um
   filé de frango"*, mostrar o texto transcrito no campo, corrigir algo e enviar. Cai na mesma
   revisão do passo 4.
6. **Dashboard** — gráfico dos últimos 7/30 dias, médias e saldo calórico. O indicador
   "Limite 2000 kcal" e a linha tracejada "Limite" seguem o limite do dia (soma das refeições).

> Os passos 4 e 5 só aparecem em datas editáveis (hoje e ontem). Câmera e microfone no
> **celular** exigem HTTPS: ver seção 10. No desktop, *Tirar foto* abre o seletor de arquivos,
> e o microfone funciona em `http://localhost`.

### Fluxo do nutricionista (login: `nutri@demo.com`)
7. **Lista de pacientes** — o João já aparece com duas pílulas vermelhas: chat **1** (a última
   mensagem dele no seed não foi lida) e IA **5** (as interações com a IA do seed, nunca vistas).
   Abrir **João**: ao lado do nome, o botão de chat tem badge **1** e a aba Histórico de IA mostra
   a pílula **5** — não abra o chat ainda; fica para o passo 17.
8. **Card de resumo de consulta** (resumo gerado por IA da última consulta).
9. Aba **Refeições** — a configuração geral do plano: no topo, os quatro cartões de refeição,
   os mesmos do diário mas sem expandir, com o limite de calorias de cada uma (o almoço mostra
   "750 kcal por dia"); depois o cartão **Alimentos do paciente** e, por fim, os valores
   diários de macros, opcionais.
   Abrir **Alimentos**: a lista dos alimentos prescritos com as tags de refeição e os chips
   que filtram por refeição. São opções para o paciente, não uma refeição montada. Cada
   alimento mostra as **Substituições**: a salada com atum aparece ligada aos dois pratos, e
   cada prato a ela — a ligação é de mão dupla. Usar **Adicionar substituição** num prato
   (a mesma lista da seleção em lote do paciente, sem os botões de - e +) e mostrar o outro
   lado ganhando a ligação; remover pelo "x" do chip. Marcar só
   **Almoço** e mostrar que **Adicionar** já vem com o almoço marcado; voltar pela seta e
   mostrar que cai de novo na aba Refeições. Mostrar o alvo do cartão
   (abre "Limite de calorias do Almoço", com **Remover limite**). Ao lado de
   **Refeições** aparece "Limite de calorias: 2000 kcal por dia" — não é digitado: é a soma
   dos limites das quatro refeições. Alterar o limite de uma refeição e mostrar que o limite
   do dia e o anel do João acompanham; remover o limite de uma refeição e mostrar o aviso
   ("Defina o limite das 4 refeições para definir o limite diário - ... kcal.") e o João
   voltando à própria estimativa. Mostrar também o ícone de nota do cartão (preenchido no
   almoço e no jantar): escrever a anotação do café da manhã, uma linha por item, salvar e
   mostrar o ícone aparecendo no café do João.
10. **Histórico de refeições** — o diário do João, dia a dia, em modo leitura (inclui o que foi
    registrado por foto e voz nos passos 4 e 5).
11. Aba **Histórico de IA** — o que o paciente consultou na IA (transparência para o nutri).
    Ao abrir, a pílula da aba some (e some também da lista de pacientes).
12. **Feedback na aba de IA** — concordar/discordar e comentar uma interação. Mostrar que trocar
    de concordo para discordo é um clique só, e que tirar a avaliação de um item sem comentário
    apaga o feedback (o item desaparece do chat do paciente).
13. **Consultas** — abrir a finalizada (com **resumo por IA**) e criar/finalizar uma nova.
14. **Convite** — mostrar o envio; e, em outra aba logado como `carlos@demo.com`, **aceitar** o
    convite pendente para vê-lo virar paciente. Alternativa: **cadastrar um paciente novo**
    pela própria lista, já vinculado ao nutri.

### Fechando o ciclo (volte para o paciente `joao@demo.com`)
15. **Ponto vermelho no ícone de chat** da barra superior — o seed já entra com feedback e uma
    mensagem da Dra. Ana não lidos, e o passo 12 acrescenta mais um feedback.
16. **Chat com o nutricionista** — a conversa em ordem cronológica, com o separador "Novas" no
    primeiro item não lido: as mensagens dos dois e, como itens próprios, o que o nutri achou de
    cada resposta da IA. Voltar e mostrar que o ponto sumiu, inclusive depois de recarregar o app.
17. **Chat ao vivo em dois navegadores** — abra o chat do João (`joao@demo.com`) num navegador e,
    em outro (ou numa janela anônima), o do João pelo nutri (`nutri@demo.com`, botão de chat da
    ficha; o badge some ao abrir). Envie uma mensagem de um lado e mostre que ela aparece no outro
    sem recarregar. Edite e exclua uma mensagem própria pelo menu dela ("editada" aparece nos dois
    lados; a excluída some). Com os dois abertos, grave um feedback na aba Histórico de IA (em
    outra aba do nutri) e mostre o item entrando no chat do paciente.
18. **Novidades ao vivo na lista do nutri** — com a lista de pacientes aberta no navegador do
    nutri, use no do João uma função de IA que entra no histórico (substituição, sugestão ou
    equivalência; o cálculo de macros e o registro por foto não entram): a pílula de IA do João
    aparece sem recarregar. Uma mensagem do João no chat faz o mesmo com a pílula de chat. Abrir
    o João e a aba Histórico de IA tira a pílula.

### Diferencial a enfatizar
Integração nativa **nutricionista + IA voltada ao paciente** numa só plataforma — a IA apoia
diretamente o paciente (registro por foto, texto e voz; macros/substituições/equivalências)
**e** dá ao nutricionista resumo de
consulta por IA e visibilidade do uso de IA do paciente. O feedback fecha esse ciclo: a
supervisão profissional sobre a IA volta ao paciente pelo mesmo canal em que a recomendação
foi dada, e não fica só no lado do nutri.

---

## 8. Precisão do discurso (o que é / não é entregue)

**Entregue (pode apresentar como pronto):** diário alimentar, seleção em lote de alimentos já
usados, registro por foto, por texto e por voz (com revisão antes de gravar),
cálculo/substituição/sugestão/equivalência por IA, dashboard, cadastro/login (usuário e
nutri), convite de paciente, cadastro de paciente pelo nutri, prescrição de alimentos com tags
de refeição e substituições entre eles (com a troca no diário do paciente), limites do nutricionista (kcal por refeição, cuja soma é o limite do dia, e macros) exibidos no
diário do paciente, anotações do nutricionista de como montar cada refeição, histórico de refeições do paciente, consulta com resumo por IA, histórico de IA do
paciente, feedback do nutricionista sobre as interações com a IA, chat entre nutricionista e
paciente em tempo real (com o feedback como item da conversa e aviso de não lidas dos dois
lados).

**Descrever com cuidado:**
- "Plano alimentar" = **alimentos prescritos** distribuídos pelas quatro refeições (tags), com
  limites de calorias e valores de macros. Não é um cardápio por dia nem restringe o que o
  paciente registra.
- Limite do dia: a soma dos limites das quatro refeições definidos pelo nutricionista, quando
  todas têm limite; senão `caloriesBurned`, a meta calórica estimada, uma **aproximação** pela fórmula de
  Mifflin-St Jeor, não uma medida.
- Os limites **não têm histórico**: dias passados mostram o limite atual. O mesmo vale para as
  anotações das refeições.
- A substituição liga o alimento **como foi prescrito**: se o paciente mudou o peso de uma
  porção ao registrar, aquilo virou outro alimento e não ganha o botão de substituir.
- O **histórico de IA não inclui o cálculo de macros** (`GetFoodMacroHandler` não grava histórico;
  apenas sugestão/substituição/equivalência são registradas) — logo, macro não recebe feedback.
- O chat é **só texto**: sem anexos, sem responder a uma mensagem específica, sem paginação
  (carrega as 500 mensagens mais recentes) e **sem recibo de leitura** — quem envia nunca sabe se
  o outro leu. O tempo real vale com a tela do chat aberta e, do lado do nutri, também na lista
  de pacientes e na ficha (pílulas de chat e de IA); o ponto do paciente é recalculado ao abrir a
  tela principal. Não há notificação *push*.
- A pílula de IA do nutri conta as interações feitas **depois da última abertura da aba
  Histórico de IA** daquele paciente; é "não visto", não "não avaliado" — avaliar não é
  necessário para ela sumir.
- O feedback sobre a IA continua sendo dado na **aba Histórico de IA**, não no chat; no chat ele
  só aparece. No desvínculo, o feedback é apagado, mas as mensagens ficam guardadas e
  inacessíveis — reaparecem se o mesmo par voltar a se vincular.
- O registro por **foto, texto e voz também não entra no histórico de IA**: o nutri vê os
  alimentos confirmados no diário (passo 10), mas não a foto nem a proposta original da IA, e
  não pode avaliá-la. A foto e o áudio não são guardados — apresente isso como escolha de
  privacidade, e o restante como limitação.
- Pesos e macros da foto são **estimativas visuais**; por isso existe a revisão antes de gravar.
- O ditado usa **transcrição no servidor** (`gpt-4o-mini-transcribe`), não reconhecimento de
  fala no aparelho.

**Trabalhos futuros (NÃO apresentar como pronto):** receitas inteligentes por IA, gamificação,
anexos e notificação *push* no chat, interpretação de exames, consultas remotas
integradas, pagamento ao nutri, app Android/iOS em Angular + Capacitor (arquitetura e
justificativa em `arquitetura-alvo.md`, seção 14.1),
supervisão do registro por foto/voz pelo nutricionista.

---

## 9. Troubleshooting rápido

| Sintoma | Causa provável | Correção |
|---|---|---|
| Toda query falha / tabela não existe | init-scripts não rodaram (volume já existia) | `docker-compose down -v && docker-compose up -d` |
| Login retorna 401 com a senha certa | hash do seed inválido | conferir `@pwd` no `seed.sql` (bcrypt, 60 chars) |
| Login não completa no browser | CORS/cookie | `FRONTEND_ORIGIN` exato = `http://localhost:4200` |
| IA responde "unavailable" | chave ausente/errada | definir **`OPENAI_KEY`** (não `OPENAI_API_KEY`) no `.env` |
| Telas vazias | banco sem seed | verificar execução do `02-seed.sql` (seção 3) |
| Botão de ditado avisa que o microfone não está disponível | página fora de contexto seguro (HTTP por IP da rede) | usar `localhost` no desktop ou HTTPS no celular (seção 10) |
| Login não persiste no celular | cookie `Secure` recusado em HTTP | HTTPS no celular (seção 10) |
| Foto da galeria não carrega no Chrome desktop | formato HEIC (iPhone) não decodificado pelo navegador | usar JPEG/PNG, ou fazer o demo de foto no celular |
| "Não identificamos um alimento na foto" | IA não achou alimento (foto escura, prato cortado) | tirar outra foto, mais de cima e com luz |

---

## 10. Demonstrar foto e voz no celular

O cookie de sessão é `Secure` e `getUserMedia` só existe em contexto seguro, então o celular
precisa abrir o front por **HTTPS**. Celular e PC na mesma Wi-Fi:

1. Descobrir o IP do PC com `ipconfig` (ex.: `192.168.15.3`).
2. Criar `frontend/proxy.phone.json` (não versionar):
   ```json
   { "/api": { "target": "http://localhost:8080", "secure": false, "changeOrigin": true } }
   ```
3. Em `frontend/src/environments/environment.ts`, trocar **temporariamente** `apiBaseUrl` para
   `'/api'`. Reverter depois (`git checkout -- frontend/src/environments/environment.ts`).
4. Subir a API aceitando a origem HTTPS (o CORS recusa a requisição se a origem não bater):
   ```bash
   FRONTEND_ORIGIN=https://192.168.15.3:4200 go run main.go
   ```
5. Subir o front exposto na rede, com certificado autoassinado:
   ```bash
   ng serve --host 0.0.0.0 --ssl --proxy-config proxy.phone.json
   ```
6. No celular, abrir `https://192.168.15.3:4200` e aceitar o aviso de certificado. Se a página
   não abrir, liberar o Node.js no Firewall do Windows para redes privadas.
