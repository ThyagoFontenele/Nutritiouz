# Casos de Uso — Nutritiouz

> **Natureza deste documento.** Modelo de casos de uso descrito em texto e tabelas
> (sem diagramas, para facilitar a edição durante a evolução do projeto). Os casos foram
> derivados do código-fonte e descrevem o comportamento **implementado**. Cada caso referencia
> os requisitos funcionais correspondentes de
> [`especificacao-requisitos.md`](especificacao-requisitos.md).
>
> **Documentos relacionados:** [`funcionalidades-por-perfil.md`](funcionalidades-por-perfil.md) ·
> [`backend-architecture.md`](backend-architecture.md) · [`guidelines-database.md`](guidelines-database.md)

---

## 1. Atores

### 1.1 Atores primários

| Ator | Descrição | Casos de uso |
|---|---|---|
| **Usuário / Paciente** | Pessoa que registra sua alimentação e acompanha seu progresso. Passa a ser designada "paciente" ao ficar vinculada a um nutricionista — por aceitar o convite dele (CDU-13) ou por ter a conta cadastrada por ele (CDU-25) —, sem que isso altere suas permissões sobre os próprios dados. | CDU-01, CDU-03 a CDU-13, CDU-23, CDU-24, CDU-26 a CDU-28, CDU-33 |
| **Nutricionista** | Profissional com registro no CRN que acompanha pacientes vinculados, prescreve alimentos e as substituições entre eles, define limites de calorias e valores de macronutrientes, anota como montar cada refeição, registra consultas, avalia as recomendações que a IA deu a eles e conversa com eles pelo chat. | CDU-02, CDU-03, CDU-07, CDU-14 a CDU-22, CDU-25, CDU-29 a CDU-32, CDU-34 |
| **Visitante** | Pessoa não autenticada. Especialização abstrata: existe apenas até concluir o cadastro ou a autenticação. | CDU-01, CDU-02, CDU-03 |

### 1.2 Ator secundário (sistema externo)

| Ator | Descrição | Participa de |
|---|---|---|
| **Serviço de IA (OpenAI)** | APIs externas de *chat completions* (texto e imagem) e de transcrição de áudio, acessadas exclusivamente pelo backend, responsáveis por estimar valores nutricionais, sugerir substituições, escolher entre candidatos, calcular equivalências calóricas, identificar alimentos em fotos e descrições, transcrever o ditado e resumir consultas. | CDU-07, CDU-09, CDU-10, CDU-11, CDU-20, CDU-26, CDU-27 |

### 1.3 Relação entre atores e pacotes funcionais

| Pacote | Usuário / Paciente | Nutricionista | Serviço de IA |
|---|:---:|:---:|:---:|
| Conta e Autenticação | ● | ● | — |
| Registro Alimentar | ● | — | ● (estimativa de macros; foto, texto e voz) |
| Assistência por IA | ● | — | ● |
| Acompanhamento | ● | — | — |
| Vínculo | ● (responde) | ● (convida) | — |
| Chat | ● | ● | — |
| Gestão de Pacientes | — | ● | — |
| Consultas | — | ● | ● (resumo) |

---

## 2. Relação de casos de uso

| ID | Caso de uso | Ator primário | Requisitos |
|---|---|---|---|
| CDU-01 | Cadastrar-se como usuário | Visitante | RF-01, RF-02 |
| CDU-02 | Cadastrar-se como nutricionista | Visitante | RF-03 |
| CDU-03 | Autenticar-se no sistema | Visitante | RF-04, RF-06, RF-07, RF-10 |
| CDU-04 | Manter perfil nutricional | Usuário | RF-08, RF-09 |
| CDU-05 | Registrar alimento em refeição | Usuário | RF-11, RF-12, RF-14, RF-15 |
| CDU-06 | Consultar diário alimentar | Usuário | RF-13, RF-17, RF-18, RF-92, RF-95 |
| CDU-07 | Estimar macronutrientes com IA | Usuário | RF-19 |
| CDU-08 | Remover alimento de refeição | Usuário | RF-16 |
| CDU-09 | Solicitar substituição de alimento | Usuário | RF-20, RF-21, RF-24, RF-25, RF-26 |
| CDU-10 | Escolher o melhor alimento entre candidatos | Usuário | RF-22, RF-24, RF-25, RF-26 |
| CDU-11 | Calcular equivalência calórica | Usuário | RF-23, RF-25, RF-26 |
| CDU-12 | Acompanhar progresso no dashboard | Usuário | RF-29 a RF-34, RF-93 |
| CDU-13 | Responder convite de nutricionista | Usuário | RF-36, RF-37 |
| CDU-14 | Convidar paciente | Nutricionista | RF-35 |
| CDU-15 | Consultar pacientes | Nutricionista | RF-39, RF-40, RF-103, RF-105 |
| CDU-16 | Prescrever alimentos ao paciente | Nutricionista | RF-41, RF-42, RF-38, RF-91 |
| CDU-17 | Auditar histórico de IA do paciente | Nutricionista | RF-43, RF-104, RF-105 |
| CDU-18 | Registrar consulta | Nutricionista | RF-44 |
| CDU-19 | Editar consulta em andamento | Nutricionista | RF-45 |
| CDU-20 | Finalizar consulta e gerar resumo | Nutricionista | RF-46 a RF-49 |
| CDU-21 | Consultar histórico de consultas | Nutricionista | RF-50, RF-51 |
| CDU-22 | Avaliar e comentar as interações de IA do paciente | Nutricionista | RF-52, RF-53, RF-54 |
| CDU-23 | Conversar com o nutricionista | Usuário / Paciente | RF-55, RF-56, RF-57, RF-98, RF-99, RF-101, RF-102 |
| CDU-24 | Registrar vários alimentos já cadastrados de uma vez | Usuário | RF-58, RF-59 |
| CDU-25 | Cadastrar paciente já vinculado | Nutricionista | RF-60, RF-61 |
| CDU-26 | Registrar refeição por foto | Usuário | RF-78 |
| CDU-27 | Registrar refeição por descrição ou ditado | Usuário | RF-79, RF-80 |
| CDU-28 | Revisar e gravar os alimentos propostos pela IA | Usuário | RF-77, RF-81, RF-82 |
| CDU-29 | Consultar o histórico de refeições do paciente | Nutricionista | RF-85, RF-93 |
| CDU-30 | Definir limites de calorias e macronutrientes do paciente | Nutricionista | RF-89, RF-90, RF-91 |
| CDU-31 | Anotar como o paciente deve montar cada refeição | Nutricionista | RF-94 |
| CDU-32 | Definir substituições entre os alimentos do paciente | Nutricionista | RF-96 |
| CDU-33 | Substituir um alimento da refeição | Usuário / Paciente | RF-97 |
| CDU-34 | Conversar com o paciente | Nutricionista | RF-98 a RF-102 |

**Relacionamentos entre casos de uso**

- CDU-05 `«extend»` CDU-07 — a estimativa de macros é acionável opcionalmente durante o registro.
- CDU-09, CDU-10 e CDU-11 `«extend»` CDU-05 — o resultado aceito abre o registro pré-preenchido.
- CDU-16 `«include»` a verificação de propriedade do paciente; idem para CDU-15, CDU-17, CDU-18, CDU-19, CDU-20, CDU-21, CDU-22, CDU-30, CDU-31, CDU-32 e CDU-34.
- CDU-16 é pré-condição de CDU-32: só alimentos prescritos ao paciente são ligados como substituição. CDU-32 é pré-condição de CDU-33, que `«extend»` CDU-06 — a troca sai do cartão do alimento no diário.
- CDU-20 `«include»` a geração de resumo pela IA, com fluxo alternativo de degradação.
- CDU-13 é pré-condição de CDU-15, CDU-16, CDU-17 e CDU-18 do lado do nutricionista. CDU-25 é a outra origem possível do mesmo vínculo, para quem ainda não tem conta.
- CDU-25 é alternativa a CDU-14 seguido de CDU-13: reaproveita a tela de CDU-01 e dispensa convite e aceite.
- CDU-22 `«extend»` CDU-17 — o histórico de IA, antes somente leitura, passa a aceitar avaliação e comentário.
- CDU-23 e CDU-34 são os dois lados da mesma conversa: o que um envia, edita ou exclui aparece ao vivo no outro.
- CDU-22 alimenta CDU-23 e CDU-34: cada feedback registrado aparece como item da conversa, nos dois lados.
- CDU-26 e CDU-27 `«include»` CDU-28 — a IA só propõe; nada é gravado sem a revisão do usuário.
- CDU-26 e CDU-27 **não** alimentam CDU-17 nem CDU-22: essas interações não são gravadas no histórico de IA, então o nutricionista não as audita nem avalia.

---

## 3. Especificação dos casos de uso — Usuário / Paciente

### CDU-01 — Cadastrar-se como usuário

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Visitante |
| **Objetivo** | Criar uma conta de usuário com perfil nutricional completo. |
| **Pré-condições** | Nenhuma sessão ativa (`loginGuard`). |
| **Pós-condições** | Registro `User` criado com senha em *hash* bcrypt e país fixado em "Brasil". |
| **Requisitos** | RF-01, RF-02 · RN-01, RN-02, RN-03, RN-04, RN-20 |

**Fluxo principal**

1. O visitante acessa a tela de cadastro.
2. **Etapa 1 — dados pessoais:** informa nome, altura, peso, gênero e data de nascimento. O seletor de data limita a idade a no mínimo 14 anos e no máximo 100.
3. **Etapa 2 — preferências:** informa nível de atividade, objetivo, tipo de dieta e alergias. O sistema calcula a meta calórica pela equação de Mifflin-St Jeor ajustada pelo multiplicador de atividade e a exibe em campo desabilitado, recalculando-a a cada alteração das etapas anteriores.
4. **Etapa 3 — credenciais:** informa e-mail, senha e confirmação de senha.
5. O sistema valida os campos obrigatórios e os intervalos das enumerações.
6. O sistema verifica que o e-mail ainda não está cadastrado.
7. O sistema gera o *hash* da senha, persiste o usuário e retorna seus dados sem a senha.

**Fluxos alternativos**

- **A1 — Senhas divergentes:** a confirmação recebe o erro `notEqual` e o envio é bloqueado no cliente.
- **A2 — Campo obrigatório ausente ou fora do intervalo:** a API retorna `400` com a identificação do parâmetro.
- **A3 — E-mail já cadastrado:** a API retorna `400` com a mensagem correspondente.
- **A4 — Data de nascimento em formato inválido:** a API retorna `400`.

---

### CDU-02 — Cadastrar-se como nutricionista

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Visitante |
| **Objetivo** | Criar uma conta profissional. |
| **Pré-condições** | Nenhuma sessão ativa. |
| **Pós-condições** | Registro `Nutritionist` criado com senha em *hash*. |
| **Requisitos** | RF-03 · RN-01, RN-02 |

**Fluxo principal**

1. O visitante informa nome, e-mail, telefone, CRN e senha.
2. O sistema valida a obrigatoriedade dos campos e o comprimento mínimo da senha.
3. O sistema verifica que o e-mail não existe **nem** na base de nutricionistas **nem** na de usuários.
4. O sistema gera o *hash* da senha e persiste o nutricionista.

**Fluxos alternativos**

- **A1 — E-mail já em uso em qualquer das duas bases:** retorno `400`.
- **A2 — CRN duplicado:** a restrição `UNIQUE` do banco impede a inserção; a API retorna `500`.

---

### CDU-03 — Autenticar-se no sistema

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Visitante (usuário ou nutricionista) |
| **Objetivo** | Obter sessão autenticada e ser direcionado à área correspondente ao seu perfil. |
| **Pré-condições** | Conta previamente criada. |
| **Pós-condições** | Cookie `Authorization` emitido; `AppContext` populado. |
| **Requisitos** | RF-04, RF-06, RF-07, RF-10 · RNF-02, RNF-03 |

**Fluxo principal**

1. O ator informa e-mail e senha no formulário correspondente ao seu perfil.
2. O sistema localiza o registro pelo e-mail e compara a senha com o *hash* armazenado.
3. O sistema emite um JWT com o identificador do principal, o papel e a expiração — 30 dias para usuário, 24 horas para nutricionista.
4. O token é gravado em cookie `HttpOnly`, `Secure`, `SameSite=Lax`, com validade equivalente.
5. Na próxima inicialização da aplicação, o contexto de sessão é recuperado e o ator é encaminhado ao diário (usuário) ou à lista de pacientes (nutricionista).

**Fluxos alternativos**

- **A1 — Credenciais inválidas:** retorno `401` com mensagem genérica, sem distinguir e-mail inexistente de senha incorreta.
- **A2 — Sessão expirada ou assinatura inválida:** requisições protegidas retornam `401`; a aplicação encaminha ao login.
- **A3 — Conta removida com token ainda válido:** a carga do principal falha e a requisição retorna `401`.
- **A4 — Papel incompatível com a rota:** requisições de nutricionista feitas por usuário retornam `403`; a navegação é redirecionada pelos *guards*.

---

### CDU-04 — Manter perfil nutricional

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Objetivo** | Atualizar dados pessoais e nutricionais ou excluir a conta. |
| **Pré-condições** | Sessão de usuário ativa. |
| **Pós-condições** | Registro `User` atualizado ou removido em cascata. |
| **Requisitos** | RF-08, RF-09 · RN-04 |

**Fluxo principal**

1. O usuário acessa o perfil e escolhe editar.
2. Altera nome, e-mail, altura, peso, alergias, tipo de dieta, objetivo, nível de atividade ou meta calórica.
3. O sistema valida os campos; a senha só é validada e re-hasheada se preenchida.
4. O sistema persiste as alterações e retorna o perfil atualizado.

**Fluxos alternativos**

- **A1 — Senha informada com menos de 6 caracteres:** retorno `400`.
- **A2 — Exclusão de conta:** o usuário confirma em diálogo; o registro é removido e as entidades dependentes caem em cascata.

---

### CDU-05 — Registrar alimento em refeição

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Objetivo** | Adicionar um alimento a uma das quatro refeições de uma data. |
| **Pré-condições** | Sessão ativa; data selecionada editável (hoje ou ontem). |
| **Pós-condições** | Vínculo em `MealFood` criado ou atualizado; refeição criada se ainda não existir. |
| **Requisitos** | RF-11, RF-12, RF-14, RF-15 · RN-05 a RN-08, RN-10 |
| **Extensões** | CDU-07 (estimar macros), CDU-09, CDU-10 e CDU-11 (resultado da IA como entrada) |

**Fluxo principal**

1. O usuário abre o formulário pelo botão **Registrar** do diário e escolhe a refeição. (O cabeçalho de cada refeição só tem o botão de lista, do CDU-24.)
2. Digita o nome do alimento. A partir de três caracteres, o sistema sugere alimentos já usados e alimentos prescritos por seu nutricionista, estes últimos sinalizados.
3. O usuário seleciona uma sugestão — que preenche todos os campos — ou informa nome e peso manualmente.
4. Os campos de macronutrientes permanecem desabilitados até que nome e peso estejam válidos; então são liberados para preenchimento manual ou por CDU-07.
5. O usuário informa a quantidade e confirma.
6. O sistema valida o tipo de refeição e a quantidade positiva.
7. O sistema localiza a refeição da data e do tipo ou a cria.
8. O sistema resolve o alimento conforme o caso: cria um novo, vincula um existente ou atualiza a quantidade se já presente na refeição.
9. A *store* local é atualizada e os totais do dia são recalculados.

**Fluxos alternativos**

- **A1 — Alimento duplicado:** já existe alimento do usuário com mesmo nome e peso; retorno `409` com mensagem específica exibida ao usuário.
- **A2 — Alimento compartilhado alterado:** o alimento está em mais de uma refeição e seus valores foram modificados; o sistema cria um **novo** alimento em vez de alterar o compartilhado.
- **A3 — Alimento em uso único alterado:** o registro existente é atualizado no lugar.
- **A4 — Alimento já presente na refeição, sem alteração de valores:** apenas a quantidade é substituída.
- **A5 — Concorrência na criação da refeição:** a violação da chave única é tratada e a refeição existente é recuperada.
- **A6 — Falha de rede ou erro interno:** notificação com ação de nova tentativa.

---

### CDU-06 — Consultar diário alimentar

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Objetivo** | Visualizar as refeições e os totais nutricionais de uma data. |
| **Pré-condições** | Sessão ativa. |
| **Requisitos** | RF-13, RF-17, RF-18, RF-92, RF-95 · RN-10, RN-19, RN-40, RN-41, RN-46 |

**Fluxo principal**

1. Ao abrir a tela inicial, o sistema carrega as refeições da data corrente do servidor.
2. As refeições são exibidas em acordeão, ordenadas por tipo, com seus alimentos, pesos, quantidades e macros.
3. O sistema exibe os totais de calorias, proteínas, carboidratos e gorduras do dia, ponderados pela quantidade, e o teto do anel de calorias — o limite de calorias do dia (soma dos limites das quatro refeições definidos pelo nutricionista), quando todas têm limite, senão a meta calórica do usuário. Os valores diários de macronutrientes ("Xg / Yg") e o limite de calorias de cada refeição ("X / Y kcal", em vermelho quando passa do limite em mais de 50 kcal) definidos pelo nutricionista aparecem ao lado do consumido; refeição com limite aparece mesmo sem registro.
4. Se o nutricionista deixou anotação de como montar uma refeição (CDU-31), o cabeçalho daquele cartão mostra um ícone de nota, em qualquer data; tocar nele abre a anotação, somente leitura, com as quebras de linha preservadas. Refeição com anotação aparece mesmo sem registro.
5. O usuário pode selecionar outra data pelo seletor; o diário é recarregado.

**Fluxos alternativos**

- **A1 — Data sem registros:** lista vazia; os totais exibem zero.
- **A2 — Data anterior a ontem:** a interface apresenta o conteúdo em modo somente-leitura.
- **A3 — Formato de data inválido na requisição:** retorno `400`.
- **A4 — Falha ao carregar:** notificação com ação de nova tentativa.

---

### CDU-07 — Estimar macronutrientes com IA

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Ator secundário** | Serviço de IA |
| **Objetivo** | Obter calorias, proteínas, carboidratos e gorduras de um alimento a partir de nome e peso. |
| **Pré-condições** | Nome com ao menos 3 caracteres e peso maior que zero; a operação é bloqueada em modo de edição. |
| **Pós-condições** | Campos de macronutrientes preenchidos e editáveis. Não há gravação em histórico. |
| **Requisitos** | RF-19 · RNF-42, RNF-43, RNF-44 |

**Fluxo principal**

1. O usuário aciona a busca de nutrientes no formulário.
2. A interface zera e desabilita os campos de macros e exibe indicador de carregamento.
3. O backend monta o contexto com o alimento e o envia ao modelo, usando o *prompt* de sistema restrito — que proíbe inventar valores, exige fontes de referência e proíbe alterar o nome do alimento.
4. A resposta é exigida em formato JSON, com raciocínio desligado, temperatura 0,2 e limite de 400 *tokens* (`max_completion_tokens`).
5. O backend valida que a resposta é JSON e a repassa ao cliente.
6. O formulário é preenchido e os campos voltam a ficar habilitados, permitindo correção manual antes de salvar.

**Fluxos alternativos**

- **A1 — Falha transitória do provedor (429 ou 5xx):** até três tentativas, com espera crescente entre elas.
- **A2 — Erro definitivo (4xx):** a repetição é abortada de imediato; retorno `500` ao cliente.
- **A3 — Resposta não é JSON válido:** retorno `500` com mensagem de formato inválido.
- **A4 — Qualquer falha:** notificação "Erro ao buscar nutrientes"; o usuário pode preencher os macros manualmente, e o registro segue disponível.

---

### CDU-08 — Remover alimento de refeição

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Objetivo** | Retirar um alimento de uma refeição do diário. |
| **Pré-condições** | Sessão ativa; a refeição pertence ao usuário. |
| **Pós-condições** | Vínculo removido; o alimento é apagado apenas se ficar órfão. |
| **Requisitos** | RF-16 · RN-09 |

**Fluxo principal**

1. O usuário aciona a remoção do alimento.
2. O sistema verifica que a refeição pertence ao usuário autenticado.
3. O sistema verifica que o alimento está de fato vinculado àquela refeição.
4. O vínculo é removido.
5. O sistema conta as demais referências ao alimento: se não houver nenhuma em refeições **nem** em prescrições de nutricionista, o alimento é apagado; caso contrário é preservado.
6. Os totais do dia são recalculados.

**Fluxos alternativos**

- **A1 — Parâmetros ausentes ou inválidos:** retorno `400`.
- **A2 — Refeição de outro usuário ou inexistente:** retorno `404`.
- **A3 — Alimento não pertence à refeição:** retorno `404`.
- **A4 — Falha ao apagar alimento órfão:** registrada em log; a remoção do vínculo é mantida.

---

### CDU-09 — Solicitar substituição de alimento

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Ator secundário** | Serviço de IA |
| **Objetivo** | Obter três alternativas caloricamente equivalentes a um alimento, adequadas ao seu perfil e ao motivo declarado. |
| **Pré-condições** | Sessão ativa; nome do alimento informado. |
| **Pós-condições** | Interação persistida em `UserAiHistory` com tipo "substituição". |
| **Requisitos** | RF-20, RF-21, RF-24, RF-25, RF-26 · RN-17, RN-18 |

**Fluxo principal**

1. O usuário abre a folha de ações de IA e escolhe "substituir alimento".
2. Informa o nome do alimento e, opcionalmente, o motivo em texto livre.
3. Uma notificação persistente indica o processamento.
4. O backend monta o contexto com o perfil nutricional do usuário, os dados do alimento e o motivo.
5. O modelo é instruído a retornar exatamente três substituições, mantendo equivalência calórica, respeitando alergias e restrições, priorizando alimentos culturalmente compatíveis com o país, considerando o motivo declarado e sem repetir os dados pessoais na resposta. Limite de 800 *tokens*.
6. O backend valida o JSON e persiste a interação no histórico — requisição, contexto e resposta.
7. As três opções são exibidas com macros e justificativa individual, além da explicação geral.
8. Ao selecionar uma opção, o usuário é levado ao formulário de registro já preenchido (CDU-05).

**Fluxos alternativos**

- **A1 — Alimento inexistente ou fora de contexto nutricional:** o modelo retorna lista vazia e uma explicação do motivo.
- **A2 — Falha do provedor após as tentativas:** retorno `500`; notificação "Erro ao buscar substituições".
- **A3 — Resposta não é JSON válido:** retorno `500`.
- **A4 — Falha ao gravar histórico:** registrada em log; a resposta é entregue normalmente.
- **A5 — Usuário fecha o resultado sem escolher:** nenhuma alteração no diário; a interação permanece registrada no histórico.

---

### CDU-10 — Escolher o melhor alimento entre candidatos

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Ator secundário** | Serviço de IA |
| **Objetivo** | Decidir, entre alimentos que o usuário tem à disposição, qual melhor atende ao seu objetivo nutricional. |
| **Pré-condições** | Sessão ativa; entre 2 e 10 candidatos informados. |
| **Pós-condições** | Interação persistida em `UserAiHistory` com tipo "sugestão". |
| **Requisitos** | RF-22, RF-24, RF-25, RF-26 · RN-17, RN-18 |

**Fluxo principal**

1. O usuário escolhe "sugerir alimento" na folha de ações.
2. O diálogo apresenta dois campos e permite adicionar até dez, removendo os excedentes; campos em branco são rejeitados.
3. O usuário confirma a lista.
4. O backend monta o contexto com o perfil do usuário e a lista de candidatos.
5. O modelo é instruído a avaliar todos os candidatos, escolher **exatamente um** — sem propor alimentos fora da lista — e justificar a escolha. Limite de 600 *tokens*.
6. O backend valida o JSON, grava o histórico e devolve a sugestão.
7. O resultado é exibido; ao aceitá-lo, o usuário segue para o registro pré-preenchido (CDU-05).

**Fluxos alternativos**

- **A1 — Lista fora do intervalo de 2 a 10:** bloqueado no cliente pelo validador do formulário; se alcançar a API, retorno `400` com mensagem específica.
- **A2 — Nenhum candidato adequado (por exemplo, todos contêm alérgeno declarado):** o modelo retorna sugestão vazia com a explicação do motivo.
- **A3 — Falha do provedor:** retorno `500`; notificação "Erro ao gerar sugestão".

---

### CDU-11 — Calcular equivalência calórica

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Ator secundário** | Serviço de IA |
| **Objetivo** | Descobrir quantos gramas de um alimento-alvo equivalem, em calorias, a uma porção de um alimento de origem. |
| **Pré-condições** | Sessão ativa; alimento de origem com nome, peso e calorias, e nome do alimento-alvo. |
| **Pós-condições** | Interação persistida em `UserAiHistory` com tipo "equivalência calórica". |
| **Requisitos** | RF-23, RF-25, RF-26 |

**Fluxo principal**

1. O usuário escolhe "equivalência calórica" na folha de ações.
2. Digita o alimento de origem; o autocomplete busca entre seus alimentos e, ao selecionar um, preenche peso e calorias automaticamente. Os valores permanecem editáveis.
3. Digita o nome do alimento-alvo e confirma.
4. O backend monta o contexto com origem e alvo e aciona o modelo, com limite de 400 *tokens*.
5. O modelo calcula a quantidade equivalente, informa os macronutrientes resultantes e explica o cálculo em até duas frases.
6. O backend valida o JSON, grava o histórico e devolve o resultado.
7. O usuário pode aceitar o resultado e registrá-lo no diário (CDU-05).

**Fluxos alternativos**

- **A1 — Campos obrigatórios ausentes:** o formulário impede a confirmação; na API, retorno `400`.
- **A2 — Falha do provedor:** retorno `500`; notificação "Erro ao calcular equivalência".

---

### CDU-12 — Acompanhar progresso no dashboard

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Objetivo** | Visualizar a evolução do consumo calórico em relação ao limite do dia. |
| **Pré-condições** | Sessão ativa. |
| **Requisitos** | RF-29 a RF-32, RF-34, RF-93 · RN-40 |

**Fluxo principal**

1. O usuário acessa o dashboard, que abre na janela de 7 dias.
2. O sistema calcula o intervalo a partir da data corrente do servidor e solicita os totais diários.
3. O backend agrega calorias e macronutrientes por dia em uma única consulta SQL, com produto pela quantidade.
4. O cliente completa com zero os dias sem registro, preservando a série contínua.
5. São exibidos: total e média de calorias — a média considerando apenas dias com registro —, o limite do dia ("Limite 2000 kcal": a soma dos limites das quatro refeições definidos pelo nutricionista, quando todas têm limite, senão a meta calórica do usuário), totais de macronutrientes e saldo calórico médio diário em relação a esse limite.
6. Em viewports com no mínimo 800 px, é exibido o gráfico de barras com a linha tracejada "Limite"; dias acima do limite são destacados em vermelho.
7. O usuário pode alternar para a janela de 30 dias, repetindo o carregamento.

**Fluxos alternativos**

- **A1 — Meta calórica igual a zero:** os indicadores dependentes da meta são suprimidos e a linha de referência não é traçada.
- **A2 — Nenhum dia com registro:** a média retorna zero, sem divisão por zero.
- **A3 — Data final anterior à inicial, formato inválido ou diferença de 366 dias ou mais:** retorno `400`.
- **A4 — Falha ao carregar:** notificação com ação de nova tentativa.
- **A5 — Viewport estreito:** apenas os indicadores numéricos são apresentados.

---

### CDU-13 — Responder convite de nutricionista

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Objetivo** | Decidir sobre o vínculo com um nutricionista que o convidou. |
| **Pré-condições** | Sessão de usuário ativa; existir convite pendente dirigido ao seu e-mail. |
| **Pós-condições** | Convite marcado como aceito ou recusado; vínculo criado apenas no aceite. |
| **Requisitos** | RF-36, RF-37 · RN-13 |

**Fluxo principal**

1. Ao inicializar a aplicação com sessão de usuário, o sistema consulta os convites pendentes.
2. Para cada convite, é aberto um diálogo modal — que não pode ser fechado por clique externo — apresentando o nome do nutricionista.
3. Havendo mais de um convite, eles são processados **em sequência**, um após a conclusão do anterior.
4. O usuário aceita ou recusa.
5. No aceite, o sistema cria o vínculo e marca o convite como aceito; na recusa, apenas marca como recusado.
6. Uma notificação confirma a decisão.

**Fluxos alternativos**

- **A1 — Nenhum convite pendente:** nenhum diálogo é apresentado.
- **A2 — Falha ao consultar convites:** a falha é silenciosa, por se tratar de fluxo não crítico.
- **A3 — Convite inexistente, já respondido ou dirigido a outro e-mail:** retorno `404`.
- **A4 — Usuário fecha o diálogo sem decidir:** o convite permanece pendente e reaparece na próxima inicialização.

---

### CDU-24 — Registrar vários alimentos já cadastrados de uma vez

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Objetivo** | Montar uma refeição selecionando de uma só vez vários alimentos que já estão no seu catálogo. |
| **Pré-condições** | Sessão ativa; data selecionada editável (hoje ou ontem); a refeição existe no diário do dia. |
| **Pós-condições** | Um vínculo em `MealFood` por alimento selecionado, criado ou com a quantidade substituída. |
| **Requisitos** | RF-58, RF-59 · RN-05, RN-06, RN-10, RN-27, RN-28 |
| **Relação** | Caminho alternativo ao CDU-05, para alimentos que já existem; não cria alimento novo. |

**Fluxo principal**

1. O usuário aciona o botão de lista no cabeçalho da refeição desejada; a refeição é expandida e o diálogo abre.
2. O sistema lista o catálogo de alimentos acessíveis ao usuário, ordenado por nome, exibindo de cada um apenas **nome, peso e calorias**, e sinalizando os prescritos pelo nutricionista.
3. Os alimentos já presentes naquela refeição aparecem **pré-selecionados**, com a quantidade atual e uma marca de "na refeição".
4. O usuário alterna a seleção clicando no alimento. Cada item selecionado revela um controle de quantidade, que começa em 1 e varia entre 1 e 99.
5. O usuário pode filtrar a lista por nome; o filtro ignora acentuação e caixa, e **preserva** a seleção já feita.
6. O usuário confirma. O sistema envia apenas os pares de identificador e quantidade.
7. O sistema valida o tipo de refeição, o tamanho do lote e cada quantidade, e verifica que **todo** identificador pertence ao catálogo acessível ao usuário.
8. O sistema localiza a refeição da data e do tipo ou a cria, e grava os vínculos em uma única operação de inserção-ou-atualização.
9. A *store* local é atualizada de uma vez e os totais do dia são recalculados.

**Fluxos alternativos**

- **A1 — Catálogo vazio:** estado explicativo orientando o usuário a registrar um alimento pelo fluxo do CDU-05.
- **A2 — Filtro sem resultado:** mensagem distinta da de catálogo vazio.
- **A3 — Nenhum alimento selecionado:** a confirmação permanece desabilitada e nenhuma requisição é feita.
- **A4 — Alimento já na refeição:** a quantidade é **substituída**, nunca somada, e nenhuma linha é duplicada.
- **A5 — Desmarcar um alimento pré-selecionado:** ele apenas fica fora do lote; **não** é removido da refeição. A remoção continua no CDU-08.
- **A6 — Identificador fora do catálogo acessível:** retorno `404` e o lote **inteiro** é reprovado, sem gravar nada nem criar a refeição.
- **A7 — Quantidade fora da faixa, lote vazio ou acima de 50 itens, identificador repetido:** retorno `400`.
- **A8 — Falha ao carregar o catálogo:** estado de erro com ação de nova tentativa.
- **A9 — Falha de rede ou erro interno ao gravar:** notificação com ação de nova tentativa, e a seleção do usuário é preservada.
- **A10 — Data anterior a ontem:** o botão não é apresentado (RN-10).

---

### CDU-26 — Registrar refeição por foto

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Ator secundário** | Serviço de IA |
| **Objetivo** | Registrar os alimentos de um prato a partir de uma foto, sem digitá-los. |
| **Pré-condições** | Sessão ativa; data selecionada editável (hoje ou ontem). |
| **Pós-condições** | Nenhuma, até a confirmação no CDU-28. A foto não é armazenada. |
| **Requisitos** | RF-78 · RN-33, RN-34, RN-35 · RNF-73, RNF-75 |
| **Relação** | `«include»` CDU-28. |

**Fluxo principal**

1. O usuário abre o botão de IA da tela do dia e escolhe *Registrar por foto*.
2. O sistema oferece *Tirar foto* (câmera traseira) e *Escolher da galeria*.
3. O usuário fotografa o prato ou escolhe uma imagem.
4. O cliente reduz o maior lado da imagem a 1 024 px, reexporta em JPEG e a envia, exibindo um indicador de análise enquanto aguarda.
5. O sistema valida o formato pelos próprios bytes do arquivo e o tamanho, e envia a imagem ao serviço de IA com o *prompt* de identificação de alimentos, sem o perfil do usuário.
6. O serviço de IA devolve os alimentos do prato, cada um com nome, peso e macronutrientes estimados, e uma explicação.
7. O sistema descarta itens inválidos, limita a lista a 10 alimentos e devolve o resultado.
8. Executa-se o CDU-28, com a foto exibida no topo da revisão.

**Fluxos alternativos**

- **A1 — Imagem que o navegador não decodifica** (por exemplo, HEIC no Chrome desktop): mensagem de erro antes de qualquer envio.
- **A2 — Arquivo acima de 5 MB:** `413` com mensagem de limite.
- **A3 — Formato diferente de JPEG, PNG ou WebP:** `400` com mensagem de formato não suportado.
- **A4 — Nenhum alimento identificado:** `422` com orientação para tentar outra foto.
- **A5 — Serviço de IA indisponível ou resposta malformada:** até duas tentativas em até 45 s cada; depois `500` e notificação de erro. O diário continua utilizável (CDU-05).
- **A6 — Data anterior a ontem:** a ação não é apresentada (RN-10).

---

### CDU-27 — Registrar refeição por descrição ou ditado

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Ator secundário** | Serviço de IA |
| **Objetivo** | Registrar uma refeição descrevendo-a em linguagem natural, por texto ou por voz. |
| **Pré-condições** | Sessão ativa; data selecionada editável. Para ditar: contexto seguro (HTTPS ou `localhost`) e permissão de microfone. |
| **Pós-condições** | Nenhuma, até a confirmação no CDU-28. O áudio não é armazenado. |
| **Requisitos** | RF-79, RF-80 · RN-33, RN-34, RN-35 · RNF-73, RNF-74, RNF-75 |
| **Relação** | `«include»` CDU-28. |

**Fluxo principal**

1. O usuário abre o botão de IA e escolhe *Descrever refeição*.
2. O sistema abre o diálogo de descrição, que não fecha por clique externo.
3. O usuário escreve a descrição (por exemplo, *"almocei arroz, feijão e um filé de frango"*) e/ou aciona o ditado (fluxo A1).
4. O usuário envia a descrição.
5. O sistema valida o texto (não vazio, até 1 000 caracteres) e o envia ao serviço de IA com o *prompt* de extração de alimentos, sem o perfil do usuário.
6. O serviço de IA devolve os alimentos citados, no mesmo formato do CDU-26.
7. Executa-se o CDU-28, com a descrição exibida no topo da revisão.

**Fluxos alternativos**

- **A1 — Ditado:** o usuário inicia a gravação; o sistema pede permissão de microfone, grava exibindo o tempo decorrido sobre o limite e para sozinho aos 60 s. Ao encerrar, o áudio é enviado para transcrição e o texto é **acrescentado** ao que já estava no campo, onde pode ser corrigido. O microfone é liberado ao encerrar ou ao fechar o diálogo. Retorna ao passo 3.
- **A2 — Microfone indisponível ou permissão negada:** mensagem explicativa; a descrição por texto continua disponível.
- **A3 — Áudio acima de 5 MB ou em formato não reconhecido:** `413` ou `400`, com a mensagem exibida no diálogo.
- **A4 — Áudio sem fala inteligível:** `422` ("Não entendemos o áudio").
- **A5 — Descrição sem nenhum alimento reconhecível:** `422` com orientação para descrever de outro jeito.
- **A6 — Serviço de IA indisponível:** até duas tentativas em até 30 s cada; depois mensagem de erro no diálogo, preservando o texto digitado.

---

### CDU-28 — Revisar e gravar os alimentos propostos pela IA

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário |
| **Objetivo** | Decidir o que a IA identificou e gravar o resultado no diário em uma única operação. |
| **Pré-condições** | CDU-26 ou CDU-27 devolveu ao menos um alimento. |
| **Pós-condições** | Alimentos gravados na refeição escolhida (novos `UserFood` ou porções reaproveitadas, mais os vínculos em `MealFood`); ou nada gravado, se descartado. |
| **Requisitos** | RF-81, RF-82 · RN-05, RN-06, RN-32, RN-36 · RNF-44 |
| **Relação** | Incluído por CDU-26 e CDU-27. |

**Fluxo principal**

1. O sistema exibe a origem (a foto ou a descrição), a explicação da IA e um cartão por alimento proposto.
2. O usuário escolhe a refeição de destino; não há valor pré-selecionado.
3. O usuário pode editar nome, peso, quantidade e macronutrientes de um item — ao mudar o peso, os macros são recalculados proporcionalmente (RF-77) — ou removê-lo.
4. O usuário confirma.
5. O sistema valida o lote inteiro (tipo de refeição, até 50 itens, nome, peso positivo, macros não negativos, quantidade entre 1 e 999).
6. Em uma única transação, o sistema localiza ou cria a refeição e, para cada item, reaproveita a porção idêntica já acessível (mesmo nome e peso) ou cria uma nova; se o alimento já estiver na refeição, soma a quantidade.
7. A *store* local é atualizada e os totais do dia são recalculados.

**Fluxos alternativos**

- **A1 — Descartar:** o diálogo fecha e nada é gravado.
- **A2 — Todos os itens removidos ou refeição não escolhida:** a confirmação permanece desabilitada.
- **A3 — Item inválido no lote:** `400` e o lote **inteiro** é reprovado (tudo-ou-nada).
- **A4 — Falha de rede ou erro interno ao gravar:** notificação de erro; a revisão permanece aberta com as edições do usuário.

---

### CDU-33 — Substituir um alimento da refeição

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário / Paciente |
| **Objetivo** | Trocar um alimento já registrado na refeição por uma das substituições que o nutricionista definiu para ele — por exemplo, a carne pelo peixe. |
| **Pré-condições** | Sessão ativa; data selecionada editável (hoje ou ontem); o alimento está na refeição e tem substituições definidas pelo nutricionista (CDU-32). |
| **Pós-condições** | O alimento sai da refeição e o substituto entra com as mesmas porções; os totais do dia são recalculados. |
| **Requisitos** | RF-97 · RN-10, RN-47, RN-48 |
| **Relação** | `«extend»` CDU-06. Diferente do CDU-09: a opção é a que o nutricionista definiu, não uma sugestão da IA. |

**Fluxo principal**

1. Ao abrir o diário, o sistema carrega as substituições definidas pelo nutricionista; os alimentos da refeição que têm alguma ganham o botão de substituir no próprio cartão.
2. O usuário aciona o botão no alimento (a carne).
3. O sistema abre a janela *Substituir "Carne"*, com o nome do alimento no título, e o cartão de cada substituto, já com as porções do alimento que sai.
4. O usuário escolhe um dos cartões (o peixe) e confirma.
5. O sistema verifica que a refeição é do usuário, que o alimento está nela e que o substituto foi ligado a ele pelo nutricionista, e faz a troca numa transação: a carne sai e o peixe entra com as mesmas porções.
6. A *store* local troca o alimento no mesmo lugar do cartão, os totais do dia são recalculados e o sistema confirma com "Alimento substituído".

**Fluxos alternativos**

- **A1 — Substituto já na refeição:** as porções se somam, até 999, e o substituto continua numa linha só (RN-48).
- **A2 — Cancelar:** a janela fecha sem alterar a refeição.
- **A3 — Ligação desfeita entre a abertura da tela e a confirmação, ou substituto forjado:** retorno `404`; a refeição não muda.
- **A4 — Porção alterada pelo paciente:** um alimento cujo peso o usuário mudou é outro alimento (RN-08) e não mostra o botão (RN-48).
- **A5 — Data anterior a ontem:** o botão não é apresentado (RN-10).
- **A6 — Falha de rede ou erro interno:** notificação de erro; a janela continua aberta para nova tentativa.

---

## 4. Especificação dos casos de uso — Nutricionista

### CDU-14 — Convidar paciente

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Solicitar vínculo com um usuário existente. |
| **Pré-condições** | Sessão de nutricionista ativa. |
| **Pós-condições** | Convite criado com status pendente. |
| **Requisitos** | RF-35 · RN-11, RN-12 |

**Fluxo principal**

1. O nutricionista aciona o convite na lista de pacientes e informa o e-mail.
2. O sistema verifica que existe uma conta de usuário com aquele e-mail.
3. Verifica que o usuário ainda não é seu paciente.
4. Verifica que não há convite pendente dele para aquele e-mail.
5. Cria o convite com status pendente e confirma o envio.

**Fluxos alternativos**

- **A1 — E-mail em branco ou carga inválida:** retorno `400`.
- **A2 — Nenhum usuário com aquele e-mail:** retorno `404`; a mensagem da API é exibida ao nutricionista. Para quem ainda não tem conta, o caminho é CDU-25.
- **A3 — Usuário já vinculado:** retorno `400`.
- **A4 — Convite pendente já existente:** retorno `400`.

---

### CDU-25 — Cadastrar paciente já vinculado

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Trazer para o sistema um paciente que ainda não tem conta, deixando-o acompanhado desde o primeiro acesso. |
| **Pré-condições** | Sessão de nutricionista ativa; o e-mail do paciente não pertence a nenhuma conta de usuário. |
| **Pós-condições** | Conta de usuário criada e linha em `NutritionistPatient` ligando-a ao nutricionista autenticado, ambas na mesma transação. |
| **Requisitos** | RF-60, RF-61 · RN-13, RN-29, RN-30 |
| **Relação** | Reaproveita a tela de CDU-01; alternativa a CDU-14 seguido de CDU-13, para quem ainda não é usuário do app. |

**Fluxo principal**

1. O nutricionista aciona *Registrar paciente* na lista de pacientes — no cabeçalho ou no estado vazio.
2. O sistema abre a **mesma tela de cadastro do auto-cadastro**, em três passos: dados pessoais, preferências e metas, dados de acesso. Muda apenas o título, o rótulo do botão final e um aviso de que as credenciais devem ser entregues ao paciente.
3. O nutricionista preenche os dados pessoais; a meta calórica diária é calculada automaticamente (RN-20) e permanece somente leitura.
4. O nutricionista define e-mail e senha inicial do paciente, com confirmação de senha.
5. O sistema valida a carga com as mesmas regras do auto-cadastro e verifica que o e-mail ainda não pertence a nenhuma conta de usuário.
6. Em uma única transação, cria a conta com a senha hasheada, cria o vínculo e recusa eventuais convites pendentes para aquele e-mail.
7. O sistema retorna à lista de pacientes, já com o novo paciente, e confirma a operação.
8. O paciente entra com as credenciais recebidas e usa o app como qualquer outro usuário, com o nutricionista visível no seu perfil.

**Fluxos alternativos**

- **A1 — Carga inválida ou campo obrigatório ausente:** retorno `400`; a tela mantém o preenchimento e o passo em que o nutricionista estava.
- **A2 — E-mail já cadastrado:** retorno `400`; a mensagem indica a colisão e nada é gravado. Para quem já tem conta o caminho é CDU-14.
- **A3 — Data de nascimento fora do formato esperado:** retorno `400`, sem criar conta.
- **A4 — Falha ao gravar conta ou vínculo:** a transação inteira é desfeita (RN-30); retorno `500` e nenhuma conta órfã permanece.
- **A5 — Convite pendente para aquele e-mail:** é automaticamente recusado no mesmo passo, pois com o vínculo firmado ele não poderia mais ser aceito.
- **A6 — O paciente desiste do acompanhamento:** ele desfaz o vínculo pelo próprio perfil (RF-61) e continua dono da conta, dos dados e do histórico.

---

### CDU-15 — Consultar pacientes

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Listar os pacientes vinculados, ver quais têm novidade e abrir a ficha de um deles. |
| **Pré-condições** | Sessão de nutricionista ativa. |
| **Requisitos** | RF-39, RF-40, RF-103, RF-105 · RN-14, RN-52 |

**Fluxo principal**

1. Ao autenticar-se, o nutricionista é direcionado à lista de pacientes.
2. O sistema lista os usuários vinculados por meio da tabela de vínculo. Cada paciente com novidade mostra, em vermelho, um indicador de chat com as mensagens dele ainda não lidas e um indicador de IA com as interações dele com a IA ainda não vistas (RN-52); sem novidade, nenhum indicador.
3. Com a lista aberta, os indicadores se atualizam sozinhos quando um paciente usa a IA ou escreve no chat.
4. Ao selecionar um paciente, o sistema verifica o vínculo e carrega seus dados pessoais e nutricionais.
5. A ficha apresenta o cartão de resumo geral (CDU-21), o botão de chat (CDU-34) e as abas Perfil (cartão de dados), Refeições (CDU-16, os limites de calorias e macronutrientes, CDU-30, e as anotações das refeições, CDU-31) e Histórico de IA (CDU-17, com o indicador de interações não vistas).

**Fluxos alternativos**

- **A1 — Nenhum paciente vinculado:** lista vazia com chamada para convidar.
- **A2 — Identificador inválido:** retorno `400`.
- **A3 — Paciente não vinculado a este nutricionista:** retorno `404` — a mesma resposta dada a um paciente inexistente, evitando revelar a existência do registro.
- **A4 — Falha ao carregar:** notificação de erro.
- **A5 — Falha ao carregar os indicadores:** a lista aparece normalmente, com os últimos indicadores conhecidos (ou nenhum); o próximo aviso tenta de novo.
- **A6 — Mais de 99 novidades:** o indicador mostra "99+".

---

### CDU-29 — Consultar o histórico de refeições do paciente

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Ver o que o paciente efetivamente comeu, dia a dia, para orientar a consulta. |
| **Pré-condições** | Paciente vinculado. |
| **Pós-condições** | Nenhuma: somente leitura. |
| **Requisitos** | RF-85, RF-93 · RN-14, RN-38, RN-40 |

**Fluxo principal**

1. Na ficha do paciente, o nutricionista aciona o histórico de refeições.
2. O sistema verifica o vínculo e carrega as refeições do dia corrente, no mesmo formato do diário do paciente.
3. O sistema exibe o anel de calorias contra a referência **do paciente** (o limite de calorias do dia — soma dos limites das quatro refeições —, quando houver, senão a meta calórica do paciente), os totais de macronutrientes e o acordeão das quatro refeições, sem ações de IA, registro, edição ou remoção.
4. O nutricionista escolhe outra data no calendário; o sistema recarrega as refeições daquele dia.

**Fluxos alternativos**

- **A1 — Dia sem registro:** refeições vazias e totais zerados.
- **A2 — Paciente não vinculado a este nutricionista:** retorno `404`.
- **A3 — Falha ao carregar:** notificação com ação de nova tentativa.

---

### CDU-16 — Prescrever alimentos ao paciente

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Manter a lista de alimentos recomendados a um paciente. |
| **Pré-condições** | Paciente vinculado. |
| **Pós-condições** | Alimento criado, alterado ou desvinculado; alimentos prescritos passam a aparecer na busca do paciente. |
| **Requisitos** | RF-41, RF-42, RF-38, RF-19, RF-77, RF-84, RF-91 · RN-09, RN-14, RN-37, RN-43, RN-47 |

**Fluxo principal — cadastrar**

1. Na aba Refeições, o nutricionista abre o cartão **Alimentos do paciente** e, na tela de alimentos, aciona **Adicionar**. Se o filtro estiver em uma refeição só, ela já vem marcada no formulário.
2. Informa nome, peso e macronutrientes — opcionalmente estimados por IA (CDU-07) — e marca as refeições em que o alimento se encaixa. Ao mudar o peso de um alimento escolhido na busca, os macros são recalculados proporcionalmente.
3. O sistema verifica o vínculo com o paciente e valida nome preenchido e peso positivo.
4. Cria o alimento com autoria do nutricionista e o vincula ao paciente na tabela-ponte.
5. O alimento passa a ser sugerido no autocomplete do paciente, sinalizado como prescrito.

**Fluxo alternativo — editar**

1. O nutricionista abre um alimento já prescrito e altera seus valores.
2. O sistema verifica a propriedade pela tabela-ponte e atualiza o registro.

**Fluxo alternativo — remover**

1. O nutricionista remove o alimento na tela de alimentos do paciente e confirma em diálogo; se o alimento tem substituições, o diálogo avisa que elas também saem.
2. O sistema remove o vínculo com o paciente, com todas as marcações de refeição (RN-43) e as substituições do alimento (RN-47).
3. O alimento só é apagado se não estiver vinculado a outro paciente **nem** presente em qualquer refeição — preservando o histórico alimentar já registrado pelo paciente.

**Fluxo alternativo — reaproveitar**

1. O nutricionista busca entre os alimentos que já prescreveu, a partir de três caracteres, e obtém até cinco resultados ordenados do mais recente ao mais antigo.

**Fluxos alternativos de exceção**

- **A1 — Nome vazio ou peso não positivo:** retorno `400`.
- **A2 — Alimento não pertencente à relação nutricionista–paciente:** retorno `404`.
- **A3 — Busca com menos de três caracteres:** retorno `400`.

---

### CDU-30 — Definir limites de calorias e macronutrientes do paciente

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Definir os valores diários de macronutrientes e o limite de calorias de cada refeição do paciente; a soma dos limites das quatro refeições forma o limite de calorias do dia. |
| **Pré-condições** | Paciente vinculado. |
| **Pós-condições** | Limites gravados e exibidos no diário, no dashboard do paciente e no histórico de refeições (CDU-06, CDU-12, CDU-29). |
| **Requisitos** | RF-89, RF-90, RF-91 · RN-14, RN-40, RN-41, RN-42, RN-44 |

**Fluxo principal**

1. Ao abrir a ficha, o sistema carrega o paciente e seus limites juntos.
2. Na aba Refeições, informa os valores diários de proteínas, carboidratos e gorduras, em gramas, e salva.
3. No cartão de uma refeição, aciona o ícone de alvo (*Limite de calorias*), informa na janela "Limite de calorias do Almoço" (por exemplo) o limite daquela refeição e salva ("Limite salvo"); a janela avisa que, com as quatro refeições preenchidas, a soma vira o limite do dia. O cabeçalho do cartão passa a mostrar o limite ("700 kcal por dia"). As calorias dos alimentos prescritos não são somadas: são opções para o paciente, não o que ele tem que comer.
4. O nutricionista repete o passo 3 para as demais refeições. Enquanto faltar limite em alguma, o cabeçalho da aba, ao lado do título "Refeições", mostra "Defina o limite das 4 refeições para definir o limite diário - 1800 kcal.", com a soma das refeições que já têm limite (sem nenhuma, a parte " - X kcal" é omitida), e o paciente segue com a própria estimativa. Com as quatro definidas, mostra "Limite de calorias: 2000 kcal por dia" — o limite do dia, calculado pelo backend (RN-44).
5. A cada salvamento, o sistema verifica o vínculo, valida os valores, substitui o conjunto inteiro de limites numa transação e devolve o limite do dia recalculado; um limite do dia enviado pelo cliente é ignorado.

**Fluxos alternativos**

- **A1 — Remover um limite:** o nutricionista esvazia o campo dos macros ou usa **Remover limite** na janela da refeição ("Limite removido"); o valor passa a "não definido" e deixa de ser exibido ao paciente. Se era um dos quatro limites de refeição, o limite do dia deixa de existir e o paciente volta a usar a própria estimativa (RN-44).
- **A2 — Valor fora dos limites ou refeição repetida:** retorno `400` (RN-41); nada é gravado.
- **A3 — Paciente não vinculado a este nutricionista:** retorno `404`.
- **A4 — Desvínculo:** os limites daquele par são removidos (RN-42).

---

### CDU-31 — Anotar como o paciente deve montar cada refeição

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Registrar, em texto livre, como o paciente deve montar uma refeição — por exemplo, "100g de proteína; 60g de arroz ou macarrão; 50g de feijão". |
| **Pré-condições** | Paciente vinculado. |
| **Pós-condições** | Anotação gravada e acessível ao paciente pelo ícone no cartão da refeição do diário (CDU-06). |
| **Requisitos** | RF-94, RF-95 · RN-14, RN-46 |

**Fluxo principal**

1. Na aba Refeições da ficha do paciente, o sistema carrega as anotações já gravadas; o ícone de nota (*Anotações da refeição*) fica preenchido nos cartões que já têm uma.
2. No cartão de uma refeição, o nutricionista aciona o ícone de nota e o sistema abre a janela "Anotações do Almoço" (por exemplo), com o texto atual quando houver.
3. O nutricionista escreve como a refeição deve ser montada, uma linha por item se quiser, e salva.
4. O sistema verifica o vínculo, descarta os espaços das pontas, grava a anotação só daquela refeição — sem mexer nos limites de calorias nem nas outras refeições — e confirma com "Anotação salva".

**Fluxos alternativos**

- **A1 — Remover a anotação:** na janela, **Remover anotação** apaga o texto da refeição ("Anotação removida") e o ícone some do diário do paciente. Texto só com espaços enviado direto à API tem o mesmo efeito.
- **A2 — Texto acima de 2 000 caracteres:** o campo não aceita mais caracteres; enviado direto à API, retorno `400` e nada é gravado (RN-46).
- **A3 — Tipo de refeição inválido na rota:** retorno `400`.
- **A4 — Paciente não vinculado a este nutricionista:** retorno `404`.
- **A5 — Cancelar:** a janela fecha sem gravar; ela só fecha pelos botões, para não perder o texto digitado.
- **A6 — Desvínculo:** as anotações daquele par são removidas (RN-46).

---

### CDU-32 — Definir substituições entre os alimentos do paciente

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Ligar alimentos prescritos ao paciente que ele pode trocar entre si — por exemplo, carne e peixe. |
| **Pré-condições** | Paciente vinculado, com ao menos dois alimentos prescritos (CDU-16). |
| **Pós-condições** | Ligação gravada nos dois sentidos; o paciente passa a ver o botão de substituir nesses alimentos do diário (CDU-33). |
| **Requisitos** | RF-96 · RN-14, RN-47 |

**Fluxo principal**

1. Na tela de alimentos do paciente, cada alimento mostra a seção **Substituições**, com os alimentos já ligados a ele.
2. O nutricionista aciona **Adicionar substituição** no alimento (a carne, por exemplo).
3. O sistema abre a mesma lista da seleção em lote do paciente (CDU-24), com busca e sem os botões de quantidade, com os demais alimentos do paciente que ainda não estão ligados a este; os que dividem refeição com ele vêm primeiro.
4. O nutricionista marca um ou mais alimentos (o peixe) e confirma.
5. O sistema verifica o vínculo e que todos os alimentos estão prescritos ao paciente, grava a ligação nos dois sentidos numa transação e confirma com "Substituição adicionada". O peixe aparece nas substituições da carne e a carne nas do peixe.

**Fluxos alternativos**

- **A1 — Remover uma substituição:** o nutricionista aciona o "x" do alimento na seção Substituições; o sistema desfaz a ligação nos dois sentidos ("Substituição removida").
- **A2 — Nenhum alimento disponível:** com todos os outros alimentos já ligados, ou só um alimento prescrito, a janela avisa que não há o que ligar.
- **A3 — Alimento não prescrito ao paciente:** enviado direto à API, retorno `404` e nada é gravado (RN-47).
- **A4 — Alimento ligado a ele mesmo, ou lista vazia:** retorno `400`.
- **A5 — Paciente não vinculado a este nutricionista:** retorno `404`.
- **A6 — Remoção do alimento ou desvínculo:** as substituições do alimento, ou todas as do par, são removidas (RN-47).

---

### CDU-17 — Auditar histórico de IA do paciente

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Verificar quais recomendações a IA forneceu ao paciente, com que entrada e em que contexto. |
| **Pré-condições** | Paciente vinculado. |
| **Requisitos** | RF-43, RF-104, RF-105 · RN-52, RNF-39, RNF-40 |

**Fluxo principal**

1. O nutricionista abre a aba de histórico de IA na ficha do paciente; o rótulo da aba mostra quantas interações ainda não foram vistas.
2. O sistema verifica o vínculo e recupera as até 200 interações mais recentes, da mais nova para a mais antiga.
3. Cada registro é normalizado para uma forma comum — explicação e lista de itens — independentemente de ter sido sugestão, substituição ou equivalência calórica; a requisição original preserva seu formato próprio.
4. A interface apresenta cada entrada com seu tipo, data, requisição original, itens retornados e explicação.
5. Mostrada a lista, o sistema registra a abertura da aba: o indicador some da aba e da lista de pacientes (CDU-15), inclusive em outras abas do navegador.

**Fluxos alternativos**

- **A1 — Identificador de paciente inválido:** retorno `400`.
- **A2 — Paciente não vinculado:** retorno `404`.
- **A3 — Registro com JSON ilegível ou tipo desconhecido:** a entrada é descartada da listagem e o problema é registrado em log, sem interromper as demais.
- **A4 — Paciente sem interações:** lista vazia.
- **A5 — Paciente usa a IA com a aba aberta:** a aba recarrega a lista, a interação nova aparece e já conta como vista.
- **A6 — Falha ao registrar a abertura:** sem aviso; o indicador continua e a próxima abertura tenta de novo.

---

### CDU-18 — Registrar consulta

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Criar o registro de um atendimento. |
| **Pré-condições** | Paciente vinculado. |
| **Pós-condições** | Consulta criada com status "em andamento". |
| **Requisitos** | RF-44 · RN-14 |

**Fluxo principal**

1. No histórico de consultas do paciente, o nutricionista aciona a criação.
2. Preenche título (obrigatório), anotações, observações importantes, próximos passos, peso, medidas corporais e data — esta última assumindo a data corrente por padrão.
3. O sistema verifica o vínculo, valida o título e persiste a consulta com status "em andamento".
4. A aplicação fecha o formulário e volta para o histórico de consultas do paciente, substituindo a rota: voltar na navegação não retorna ao formulário já enviado.

**Fluxos alternativos**

- **A1 — Título ausente:** o formulário bloqueia o envio; na API, retorno `400`.
- **A2 — Paciente não vinculado:** retorno `404`.
- **A3 — Falha ao persistir:** notificação "Erro ao criar a consulta"; o formulário continua aberto com os dados preenchidos.
- **A4 — Acionamento repetido:** enquanto a criação está em andamento o botão fica bloqueado e novos acionamentos são ignorados; depois de criada, a tela passa a editar a consulta recém-criada. Em nenhum caso um segundo acionamento gera uma segunda consulta.
- **A5 — Saída com dados não salvos:** ao sair da tela (voltar, link ou botão do navegador) com o formulário preenchido e não salvo, o sistema pede confirmação e só descarta o rascunho se ela for dada; recarregar ou fechar a aba dispara o aviso nativo do navegador.

---

### CDU-19 — Editar consulta em andamento

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Complementar ou corrigir os dados de uma consulta ainda não finalizada. |
| **Pré-condições** | Consulta existente, pertencente ao nutricionista e ao paciente, com status "em andamento". |
| **Requisitos** | RF-45 · RN-15 |

**Fluxo principal**

1. O nutricionista abre a consulta e altera os campos desejados.
2. O sistema verifica o vínculo, localiza a consulta no escopo do nutricionista e do paciente e confirma que ela não está finalizada.
3. Valida o título e aplica as alterações; a data só é sobrescrita se enviada.
4. Persiste e confirma a operação.

**Fluxos alternativos**

- **A1 — Consulta já finalizada:** retorno `409`; a consulta é imutável.
- **A2 — Consulta inexistente ou de outro paciente:** retorno `404`.
- **A3 — Identificadores inválidos:** retorno `400`.
- **A4 — Saída com alterações não salvas:** mesma proteção do CDU-18 (A5) — confirmação antes de descartar o que foi digitado.

---

### CDU-20 — Finalizar consulta e gerar resumo

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Ator secundário** | Serviço de IA |
| **Objetivo** | Encerrar o atendimento e obter um resumo clínico-nutricional que destaque a evolução do paciente. |
| **Pré-condições** | Consulta em andamento pertencente ao nutricionista e ao paciente. |
| **Pós-condições** | Consulta com status "finalizada" e, quando bem-sucedida, com resumo persistido. |
| **Requisitos** | RF-46, RF-47, RF-48, RF-49 · RN-15, RN-16, RNF-11, RNF-45 |

**Fluxo principal**

1. O nutricionista aciona a finalização; as alterações pendentes do formulário são enviadas junto.
2. O sistema verifica o vínculo, carrega a consulta e confirma que ela não está finalizada.
3. As edições enviadas são aplicadas, desde que o título esteja preenchido.
4. O status passa a "finalizada".
5. O sistema busca o resumo da última consulta finalizada do mesmo paciente com o mesmo nutricionista, excluindo a atual.
6. Monta o contexto com os dados da consulta atual — título, anotações, observações, próximos passos, peso, medidas e data — e o resumo anterior.
7. O modelo é instruído a produzir um resumo de no máximo cerca de seis frases, destinado ao nutricionista, sintetizando apenas o que foi fornecido, sem diagnóstico nem prescrição clínica; havendo resumo anterior, deve destacar a evolução — variação de peso, adesão aos próximos passos —, e não havendo, deve tratar o atendimento como primeira consulta. Limite de 700 *tokens*.
8. O resumo é extraído da resposta JSON e gravado junto à consulta.
9. A interface confirma "Consulta finalizada" e o resumo passa a alimentar o cartão de resumo geral da ficha do paciente.

**Fluxos alternativos**

- **A1 — Primeira consulta finalizada do paciente:** não há resumo anterior; o contexto envia o campo vazio e o modelo trata o atendimento como inicial.
- **A2 — Falha do provedor após as tentativas:** o erro é registrado e o resumo fica vazio; a consulta **é finalizada assim mesmo** e a interface informa que o resumo não pôde ser gerado.
- **A3 — Resposta da IA não é JSON válido:** mesmo tratamento de A2.
- **A4 — Consulta já finalizada:** retorno `409`.
- **A5 — Falha ao persistir a consulta finalizada:** retorno `500`; notificação "Erro ao finalizar a consulta".
- **A6 — Falha ao carregar o resumo anterior por erro de banco:** registrada em log; a geração prossegue sem contexto anterior.

---

### CDU-21 — Consultar histórico de consultas

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Revisar os atendimentos anteriores e o resumo mais recente do paciente. |
| **Pré-condições** | Paciente vinculado. |
| **Requisitos** | RF-50, RF-51 |

**Fluxo principal**

1. Na ficha do paciente, o cartão de resumo geral apresenta o resumo da **última consulta finalizada**, com título e data.
2. O nutricionista abre o histórico e o sistema lista até 200 consultas, ordenadas da mais recente para a mais antiga.
3. Cada item traz título, status, peso, data e a indicação de possuir ou não resumo — sem carregar os textos longos.
4. Ao selecionar um item, a consulta completa é carregada.

**Fluxos alternativos**

- **A1 — Nenhuma consulta finalizada:** o cartão de resumo retorna vazio, com resposta bem-sucedida e sem identificador de consulta.
- **A2 — Nenhuma consulta registrada:** lista vazia com chamada para criar a primeira.
- **A3 — Paciente não vinculado:** retorno `404`.
- **A4 — Falha ao carregar:** notificação de erro.

---

### CDU-22 — Avaliar e comentar as interações de IA do paciente

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Registrar concordância, discordância ou orientação escrita sobre cada recomendação que a IA deu ao paciente. |
| **Pré-condições** | Paciente vinculado, com ao menos uma interação de IA registrada. |
| **Pós-condições** | Existe no máximo um feedback do nutricionista para a interação, sinalizado ao paciente como não lido. |
| **Requisitos** | RF-52, RF-53, RF-54 · RN-22, RN-23, RN-24, RNF-47 |

**Fluxo principal**

1. Na aba de histórico de IA da ficha do paciente, cada interação exibe os controles de concordância, discordância e comentário, já refletindo o feedback salvo anteriormente.
2. O nutricionista marca uma avaliação, escreve um comentário, ou ambos.
3. O sistema verifica que o paciente é dele e que a interação é daquele paciente, e grava um único registro por interação — atualizando o existente quando houver.
4. O comentário só é gravado em confirmação explícita, com espaços das pontas descartados.
5. O feedback passa a contar como não lido para o paciente.

**Fluxos alternativos**

- **A1 — Troca de avaliação:** marcar a avaliação oposta substitui a anterior em uma única operação, sem desmarcação intermediária.
- **A2 — Remoção da avaliação:** tocar na avaliação já ativa devolve a interação ao estado sem avaliação.
- **A3 — Feedback esvaziado:** sem avaliação e sem comentário, o registro é removido e a interação deixa a tela do paciente.
- **A4 — Edição de feedback já lido:** o registro volta à condição de não lido.
- **A5 — Paciente não vinculado ou interação de outro paciente:** retorno `404`.
- **A6 — Comentário acima do limite:** retorno `400`.
- **A7 — Falha ao salvar:** a interface informa o erro, oferece nova tentativa e mantém exibido o último estado confirmado pelo servidor.

---

### CDU-23 — Conversar com o nutricionista

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Usuário / Paciente |
| **Objetivo** | Trocar mensagens com o nutricionista e saber o que ele achou de cada resposta que a IA lhe deu. |
| **Pré-condições** | Nutricionista vinculado. |
| **Pós-condições** | As mensagens do nutricionista e o feedback pendentes ficam marcados como lidos; as mensagens enviadas, editadas ou excluídas pelo paciente aparecem assim para o nutricionista. |
| **Requisitos** | RF-55, RF-56, RF-57, RF-98, RF-99, RF-101, RF-102 · RN-25, RN-49, RN-50, RN-51, RNF-46, RNF-48, RNF-77 |

> Antes do chat, este caso era "Ler o feedback do nutricionista", numa tela somente
> leitura (`/feedback-nutricionista`). A tela virou o chat; o feedback continua nele, como item
> da conversa.

**Fluxo principal**

1. Havendo mensagem do nutricionista ou feedback não lido, o ícone de chat da barra superior da tela principal exibe um ponto vermelho.
2. O paciente aciona o ícone e o sistema abre o chat (`/chat-nutricionista`), com o nome do nutricionista no topo e a conversa em ordem cronológica crescente: as mensagens dos dois e, como itens próprios, as interações com a IA que receberam feedback (solicitação, resposta, avaliação e comentário), posicionadas pela data da última edição do feedback.
3. A conversa é separada por dia ("Hoje", "Ontem" ou a data); um separador "Novas" marca o primeiro item não lido, e a tela abre rolada até ele.
4. A abertura marca todo o pendente — mensagens e feedback — como lido em uma única operação, e o ponto desaparece. O nutricionista não é avisado da leitura.
5. O paciente escreve no campo da parte de baixo e envia pelo botão (ou Enter, em teclado físico). O sistema descarta os espaços das pontas, grava a mensagem e só então a mostra na conversa.
6. Enquanto a tela está aberta, o que o nutricionista envia, edita ou exclui — e o feedback que ele grava ou remove — aparece sem recarregar a página.

**Fluxos alternativos**

- **A1 — Conversa vazia:** estado vazio explicativo, sem lista e sem carregamento indefinido.
- **A2 — Sem nutricionista vinculado:** o ícone não é exibido; a conversa responde vazia e o envio é recusado com `404`.
- **A3 — Falha na marcação de leitura:** a leitura não é registrada e o indicador reaparece na próxima carga, sem aviso ao paciente.
- **A4 — Feedback removido pelo nutricionista:** o item deixa a conversa, inclusive se já havia sido lido.
- **A5 — Editar a própria mensagem:** pelo menu da mensagem, **Editar** carrega o texto no campo; ao salvar, a mensagem passa a exibir "editada" para os dois lados. Editar não volta a mensagem a não lida.
- **A6 — Excluir a própria mensagem:** pelo menu da mensagem, **Excluir** pede confirmação; confirmada, a mensagem some da conversa para os dois lados, de forma definitiva.
- **A7 — Mensagem de outro autor ou de outra conversa (enviada direto à API):** retorno `404`; nada muda.
- **A8 — Mensagem vazia ou acima de 2 000 caracteres:** o botão de enviar fica desabilitado e o campo não aceita mais texto; enviada direto à API, `400`.
- **A9 — Conexão em tempo real caída:** o navegador reconecta sozinho; quando desiste (401/404), o cliente tenta de novo após 2, 5, 10 e 30 s. Cada reconexão recarrega a conversa, recuperando o que chegou nesse meio-tempo.
- **A10 — Vínculo desfeito com o chat aberto:** a conversa recarrega e fica indisponível. As mensagens ficam guardadas, mas inacessíveis aos dois lados; se o mesmo par voltar a se vincular, a conversa reaparece (RN-25).
- **A11 — Falha ao enviar, editar ou excluir:** notificação de erro; a conversa mostra apenas o que o servidor confirmou.

---

### CDU-34 — Conversar com o paciente

| Campo | Conteúdo |
|---|---|
| **Ator primário** | Nutricionista |
| **Objetivo** | Trocar mensagens com um paciente vinculado, com o feedback que deu sobre a IA no contexto da conversa. |
| **Pré-condições** | Paciente vinculado a este nutricionista. |
| **Pós-condições** | As mensagens do paciente ficam marcadas como lidas; as mensagens enviadas, editadas ou excluídas pelo nutricionista aparecem assim para o paciente. |
| **Requisitos** | RF-98 a RF-102 · RN-14, RN-49, RN-50, RN-51, RNF-48, RNF-77 |

**Fluxo principal**

1. Na ficha do paciente (CDU-15), ao lado do nome, o botão de chat mostra a quantidade de mensagens do paciente ainda não lidas, atualizada em tempo real.
2. O nutricionista aciona o botão e o sistema abre o chat com aquele paciente numa tela própria (`/nutritionist/patients/:id/chat`), com o nome do paciente no topo.
3. A conversa é a mesma que o paciente vê (CDU-23): mensagens dos dois e o feedback que o nutricionista deu na aba Histórico de IA (CDU-22), cada um como item da conversa, em ordem cronológica, com separadores de dia e "Novas".
4. A abertura marca as mensagens do paciente como lidas. O paciente não é avisado da leitura.
5. O nutricionista escreve e envia; edita ou exclui as próprias mensagens como no CDU-23 (A5, A6).
6. Enquanto a tela está aberta, o que o paciente envia, edita ou exclui aparece sem recarregar a página.

**Fluxos alternativos**

- **A1 — Conversa vazia:** estado vazio que lembra que o feedback do Histórico de IA também aparece ali.
- **A2 — Paciente de outro nutricionista ou inexistente:** retorno `404`, indistinguível de paciente inexistente.
- **A3 — Avaliar uma resposta da IA:** não é feito no chat. O nutricionista usa a aba Histórico de IA (CDU-22), e o feedback gravado entra na conversa dos dois lados.
- **A4 — Mensagem do paciente (enviada direto à API para edição ou exclusão):** retorno `404`; nada muda.
- **A5 — Mensagem vazia ou acima de 2 000 caracteres:** como no CDU-23 (A8).
- **A6 — Conexão em tempo real caída:** como no CDU-23 (A9).

---

## 5. Matriz de rastreabilidade — Casos de uso × Requisitos funcionais

| RF | Caso(s) de uso |
|---|---|
| RF-01, RF-02 | CDU-01 |
| RF-03 | CDU-02 |
| RF-04, RF-06, RF-07, RF-10 | CDU-03 |
| RF-05 | CDU-03 (encerramento) |
| RF-08, RF-09 | CDU-04 |
| RF-11, RF-12, RF-15 | CDU-05 |
| RF-13, RF-17, RF-18 | CDU-06 |
| RF-14 | CDU-05 |
| RF-16 | CDU-08 |
| RF-19 | CDU-07, CDU-16 |
| RF-20, RF-21 | CDU-09 |
| RF-22 | CDU-10 |
| RF-23 | CDU-11 |
| RF-24 | CDU-09, CDU-10 |
| RF-25 | CDU-09, CDU-10, CDU-11 |
| RF-26 | CDU-09, CDU-10, CDU-11 |
| RF-27, RF-28 | CDU-07, CDU-09, CDU-10, CDU-11, CDU-20 |
| RF-29 a RF-34 | CDU-12 |
| RF-35 | CDU-14 |
| RF-36, RF-37 | CDU-13 |
| RF-38 | CDU-05, CDU-16 |
| RF-39, RF-40 | CDU-15 |
| RF-41, RF-42 | CDU-16 |
| RF-43 | CDU-17 |
| RF-44 | CDU-18 |
| RF-45 | CDU-19 |
| RF-46 a RF-49 | CDU-20 |
| RF-50, RF-51 | CDU-21 |
| RF-52, RF-53, RF-54 | CDU-22 |
| RF-55, RF-56, RF-57 | CDU-23 |
| RF-58, RF-59 | CDU-24 |
| RF-60, RF-61 | CDU-25 |
| RF-77 | CDU-05, CDU-16, CDU-28 |
| RF-78 | CDU-26 |
| RF-79, RF-80 | CDU-27 |
| RF-81, RF-82 | CDU-28 |
| RF-84 | CDU-16, CDU-24 |
| RF-85 | CDU-29 |
| RF-89, RF-90 | CDU-30 |
| RF-91 | CDU-16, CDU-30 |
| RF-92 | CDU-06 |
| RF-93 | CDU-12, CDU-29 |
| RF-94 | CDU-31 |
| RF-95 | CDU-06, CDU-31 |
| RF-96 | CDU-32 |
| RF-97 | CDU-33 |
| RF-98, RF-99, RF-101, RF-102 | CDU-23, CDU-34 |
| RF-100 | CDU-34 |
| RF-103 | CDU-15 |
| RF-104 | CDU-17 |
| RF-105 | CDU-15, CDU-17, CDU-34 |

---

## 6. Cenários de teste sugeridos

Cenários derivados dos fluxos alternativos, úteis como base para a seção de validação do
artigo e para a construção de uma suíte de testes.

| # | Cenário | Caso de uso | Resultado esperado |
|---|---|---|---|
| T-01 | Cadastro com e-mail já existente | CDU-01 | `400` com mensagem de e-mail cadastrado |
| T-02 | Cadastro de nutricionista com e-mail de usuário comum | CDU-02 | `400`; e o inverso **não** é bloqueado (ver observação 2 da SRS) |
| T-03 | Login com senha incorreta | CDU-03 | `401` genérico, sem distinguir a causa |
| T-04 | Usuário comum acessando endpoint de nutricionista | CDU-03 | `403` |
| T-05 | Requisição com cookie expirado | CDU-03 | `401` |
| T-06 | Dois registros simultâneos do mesmo tipo de refeição no mesmo dia | CDU-05 | Uma única refeição criada; segundo registro reaproveita a existente |
| T-07 | Alimento com nome e peso iguais aos de uma porção já acessível | CDU-05 | Porção existente reaproveitada, com os macros dela; nenhuma linha nova em `UserFood` |
| T-08 | Edição de alimento presente em duas refeições | CDU-05 | Novo alimento criado; a outra refeição permanece inalterada |
| T-09 | Remoção de alimento também prescrito por nutricionista | CDU-08 | Vínculo removido; alimento preservado |
| T-10 | Sugestão de IA com 1 candidato | CDU-10 | `400` |
| T-11 | Sugestão de IA com 11 candidatos | CDU-10 | `400` |
| T-12 | Provedor de IA indisponível durante substituição | CDU-09 | Três tentativas; depois `500`; diário permanece utilizável |
| T-13 | Provedor de IA retorna 401 (chave inválida) | CDU-07 | Aborta sem repetir; `500` |
| T-14 | Resposta da IA com JSON malformado | CDU-09 | `500`; nada persistido no diário |
| T-15 | Alergia declarada presente em todos os candidatos | CDU-10 | Sugestão vazia com explicação |
| T-16 | Intervalo do dashboard com 366 dias ou mais de diferença, ou data final anterior à inicial | CDU-12 | `400` |
| T-17 | Dashboard sem nenhum dia registrado | CDU-12 | Médias iguais a zero, sem divisão por zero |
| T-18 | Convite para e-mail sem conta | CDU-14 | `404` |
| T-19 | Segundo convite pendente para o mesmo e-mail | CDU-14 | `400` |
| T-20 | Recusa de convite | CDU-13 | Convite recusado; nenhum vínculo criado; dados inacessíveis ao nutricionista |
| T-21 | Nutricionista acessando paciente de outro profissional | CDU-15 | `404`, indistinguível de paciente inexistente |
| T-22 | Edição de consulta finalizada | CDU-19 | `409` |
| T-23 | Finalização com falha na geração do resumo | CDU-20 | Consulta finalizada com resumo vazio e aviso na interface |
| T-24 | Finalização da segunda consulta do paciente | CDU-20 | Resumo faz referência à evolução em relação ao anterior |
| T-25 | Ficha de paciente sem consulta finalizada | CDU-21 | Cartão de resumo vazio, com resposta bem-sucedida |
| T-26 | Histórico de IA com registro corrompido | CDU-17 | Entrada omitida; demais listadas normalmente |
| T-27 | Concordância seguida de discordância na mesma interação | CDU-22 | Um único registro, com a avaliação final; sem estado intermediário |
| T-28 | Avaliação removida em interação sem comentário | CDU-22 | Registro apagado; interação idêntica a uma nunca avaliada |
| T-29 | Reenvio repetido do mesmo feedback | CDU-22 | Sempre um registro por nutricionista e interação |
| T-30 | Edição de feedback já lido pelo paciente | CDU-22 | Registro volta a não lido e o indicador reaparece |
| T-31 | Falha de rede ao salvar feedback | CDU-22 | Erro informado, nova tentativa oferecida e estado anterior preservado |
| T-32 | Abertura do chat com três feedbacks e uma mensagem do nutricionista não lidos | CDU-23 | Todos marcados como lidos numa só operação; indicador desaparece |
| T-33 | Paciente sem nenhum feedback nem mensagem | CDU-23 | Estado vazio explicativo |
| T-34 | Paciente sem nutricionista vinculado | CDU-23 | Ícone ausente na barra superior |
| T-35 | Desvínculo com feedback existente | CDU-13, CDU-23 | Feedback do par removido junto com as prescrições (as mensagens do chat ficam; ver T-84) |
| T-36 | Confirmação repetida do mesmo lote, sem alterar quantidades | CDU-24 | Nenhum erro e nenhuma linha duplicada em `MealFood` |
| T-37 | Lote com um identificador de alimento de outro usuário | CDU-24 | `404`; nada gravado e refeição não criada |
| T-38 | Alimento prescrito, desprescrito e ainda presente em refeição | CDU-24 | Continua listado no catálogo, sem a marca de nutricionista |
| T-39 | Cadastro de paciente com e-mail inédito | CDU-25 | Conta criada, vínculo criado e paciente na lista, sem convite |
| T-40 | Cadastro de paciente com e-mail já usado por outra conta | CDU-25 | `400`; nenhuma conta criada e nenhum vínculo novo |
| T-41 | Cadastro para e-mail com convite pendente de outro nutricionista | CDU-25 | Convite recusado automaticamente; um único vínculo, o de quem cadastrou |
| T-42 | Paciente cadastrado pelo nutricionista desfaz o vínculo | CDU-25 | Conta preservada e sem nutricionista; prescrições fora do diário |
| T-43 | Foto de prato com três alimentos visíveis | CDU-26 | Três itens propostos, com peso e macros; nada gravado antes da revisão |
| T-44 | Foto sem alimento (paisagem, documento) | CDU-26 | `422` com orientação para tentar outra foto |
| T-45 | Arquivo de texto renomeado para `.jpg` | CDU-26 | `400`: o tipo é detectado pelos bytes, não pela extensão |
| T-46 | Imagem acima de 5 MB enviada direto à API | CDU-26 | `413` |
| T-47 | Ditado interrompido pelo limite de 60 s | CDU-27 | Gravação para sozinha; texto transcrito acrescentado ao campo |
| T-48 | Ditado com texto já escrito no campo | CDU-27 | A transcrição entra depois do texto existente, sem substituí-lo |
| T-49 | Fechar o diálogo durante a gravação | CDU-27 | Gravação descartada e microfone liberado (indicador do sistema apaga) |
| T-50 | Descrição com 1 001 caracteres | CDU-27 | Envio bloqueado no cliente; `400` se enviada direto à API |
| T-51 | Revisão confirmada com um item cujo nome e peso já existem no catálogo | CDU-28 | Porção reaproveitada; se já estiver na refeição, quantidade somada |
| T-52 | Revisão com um item de peso zero enviada direto à API | CDU-28 | `400`; nenhum item do lote gravado |
| T-53 | Descartar a revisão | CDU-28 | Nenhuma alteração no diário, em `UserFood` nem em `UserAiHistory` |
| T-54 | Registro por foto seguido de consulta ao histórico de IA pelo nutricionista | CDU-26, CDU-17 | Alimentos aparecem no diário do paciente; nenhuma entrada nova no histórico de IA |
| T-55 | Alimento marcado pelo nutricionista só para o almoço, aberto o lote do jantar | CDU-16, CDU-24 | Alimento listado (não escondido), depois dos marcados para o jantar e dos já registrados no jantar |
| T-56 | Paciente abre o lote de uma refeição com alimentos que tenham tags | CDU-24 | Nenhuma tag exibida ao paciente; só a ordem muda |
| T-57 | Nutricionista abre o histórico de refeições de paciente de outro profissional | CDU-29 | `404`, indistinguível de paciente inexistente |
| T-58 | Nutricionista navega para um dia sem registros do paciente | CDU-29 | Refeições vazias e totais zerados, sem ações de edição |
| T-59 | Nutricionista escolhe "Arroz branco 150 g" na busca e muda o peso para 100 g | CDU-16 | Calorias e macros do formulário recalculados para dois terços dos valores de 150 g, ainda editáveis |
| T-60 | Nutricionista remove do cartão do almoço um alimento marcado para almoço e jantar | CDU-16 | Alimento continua prescrito, só no cartão do jantar |
| T-61 | Limite de 0 kcal ou dois limites para a mesma refeição enviados direto à API | CDU-30 | `400`; limites anteriores preservados |
| T-62 | Paciente com limite nas quatro refeições (limite do dia de 2000 kcal) atualiza o próprio peso | CDU-30, CDU-06 | Limite do dia mantido no anel; só a estimativa muda |
| T-63 | Desvínculo de paciente com limites | CDU-30 | Limites removidos; o diário volta a usar a estimativa do paciente e não mostra valores de macros nem limites de refeição |
| T-64 | Nutricionista define limite em só três refeições (somando 1800 kcal) | CDU-30, CDU-06 | `dailyCalories` nulo; a aba mostra "Defina o limite das 4 refeições para definir o limite diário - 1800 kcal." e o anel do paciente usa a estimativa; ao definir a quarta, o limite do dia vira a soma das quatro |
| T-65 | `PUT .../goals` enviado direto à API com `dailyCalories: 5000` e limite nas quatro refeições | CDU-30 | `dailyCalories` da resposta é a soma das refeições; o valor enviado é ignorado |
| T-66 | Nutricionista grava no almoço "100g de proteína; 60g de arroz ou macarrão; 50g de feijão", uma linha por item | CDU-31, CDU-06 | O ícone do almoço fica preenchido na aba Refeições; no diário do paciente o cartão do almoço ganha o ícone de nota e a janela mostra o texto com as três linhas; os limites de calorias não mudam |
| T-67 | Paciente sem nada registrado num dia passado, com anotação só no jantar | CDU-06 | O cartão do jantar aparece com o ícone, mesmo fora da janela de edição e sem o botão de adicionar |
| T-68 | Nutricionista usa **Remover anotação** no almoço | CDU-31 | "Anotação removida"; o ícone volta a ficar vazado na aba e some do diário do paciente |
| T-69 | `PUT .../meal-notes/5` ou texto com 2 001 caracteres enviado direto à API | CDU-31 | `400`; anotação anterior preservada |
| T-70 | Desvínculo de paciente com anotações | CDU-31 | `GET /api/user/meal-notes` devolve `[]`; nenhum cartão do diário mostra o ícone |
| T-71 | Nutricionista liga o peixe à carne pelo **Adicionar substituição** da carne | CDU-32 | "Substituição adicionada"; a carne mostra o peixe nas substituições e o peixe mostra a carne |
| T-72 | Mesmo alimento prescrito a dois pacientes, com substituição ligada só para um | CDU-32 | O outro paciente não vê a substituição, nem na tela do nutricionista nem no diário |
| T-73 | Nutricionista remove, pelo "x" do peixe, a substituição da carne | CDU-32 | "Substituição removida"; a ligação some dos dois alimentos e o botão de substituir some do diário |
| T-74 | `POST .../foods/:foodId/substitutes` com um alimento prescrito a outro paciente, ou com o próprio `foodId` | CDU-32 | `404` ou `400`; nada é gravado |
| T-75 | Paciente com 2 porções de carne no almoço troca pelo peixe | CDU-33 | "Alimento substituído"; o almoço tem 2 porções de peixe no lugar da carne e os totais do dia mudam |
| T-76 | Troca da carne pelo peixe com 1 porção de peixe já no almoço | CDU-33 | O peixe fica numa linha só, com 3 porções; a carne sai |
| T-77 | Nutricionista remove a prescrição do peixe, ou desfaz o vínculo | CDU-32, CDU-33 | As substituições do peixe, ou todas as do paciente, somem; `GET /api/user/food-substitutes` não as devolve |
| T-78 | Paciente envia uma mensagem com o chat do nutricionista aberto em outro navegador | CDU-23, CDU-34 | A mensagem aparece no chat do nutricionista sem recarregar a página |
| T-79 | Nutricionista abre a ficha do paciente com duas mensagens dele não lidas e então o chat | CDU-34 | O botão de chat mostra 2; aberto o chat, as mensagens ficam lidas e o paciente não recebe aviso de leitura |
| T-80 | Mensagem com só espaços, ou com 2 001 caracteres, enviada direto à API | CDU-23, CDU-34 | `400`; nada gravado |
| T-81 | Paciente edita a própria mensagem | CDU-23 | Texto trocado e marca "editada" nos dois lados; o badge do nutricionista não volta a contar a mensagem já lida |
| T-82 | `PUT` ou `DELETE` de mensagem do outro lado, ou de outra conversa, direto à API | CDU-23, CDU-34 | `404`; mensagem intacta |
| T-83 | Nutricionista grava feedback numa interação na aba Histórico de IA com o chat do paciente aberto | CDU-22, CDU-23 | O item do feedback entra na conversa do paciente sem recarregar; editado depois, vai para o fim da conversa |
| T-84 | Desvínculo com mensagens no chat e novo vínculo do mesmo par | CDU-23, CDU-34 | Após o desvínculo o chat fica indisponível aos dois (`404` no nutricionista, conversa vazia no paciente); com o novo vínculo, as mensagens antigas reaparecem e o feedback não |
| T-85 | Nutricionista abre o chat de paciente de outro profissional | CDU-34 | `404`, indistinguível de paciente inexistente |
| T-86 | Paciente usa a IA (substituição) com a lista de pacientes do nutricionista aberta em outro navegador | CDU-15 | O indicador de IA do paciente aparece, ou aumenta, sem recarregar a página |
| T-87 | Nutricionista abre a aba Histórico de IA de um paciente com 3 interações não vistas | CDU-17 | O rótulo mostra 3 antes; mostrada a lista, o indicador some da aba e da lista de pacientes |
| T-88 | Paciente usa a IA com a aba Histórico de IA dele aberta | CDU-17 | A interação nova entra na lista sem recarregar a página; o indicador da aba, se chegar a aparecer, some assim que a lista recarrega |
| T-89 | Paciente só usa o cálculo de macros, ou registra por foto | CDU-15, CDU-17 | Nenhum indicador de IA: essas operações não aparecem na aba |
| T-90 | Paciente desvinculado com mensagens não lidas, depois vinculado de novo ao mesmo nutricionista | CDU-15 | Fora do vínculo, nada aparece na lista; no novo vínculo, as mensagens antigas não lidas voltam a contar e todo o histórico de IA conta como não visto |
| T-91 | `GET .../notifications` ou `POST .../ai-history/seen` para paciente de outro nutricionista | CDU-15, CDU-17 | `404`; nada gravado |

---

*Documento gerado a partir da análise do código-fonte do repositório. Última revisão: outubro de 2026.*
