---
name: tcc-nutritiouz
description: >-
  Use ao escrever, revisar ou estruturar o TCC (monografia) do app Nutritiouz; ao explicar
  como o projeto de apoio nutricional funciona; ao mapear funcionalidades para capítulos da
  monografia; ou quando o usuário mencionar "TCC", "Nutritiouz", pesquisa de mercado de apps
  de nutrição, ou pedir ajuda com objetivo/introdução/referencial/desenvolvimento do trabalho.
---

# TCC Nutritiouz — apoio à escrita da monografia

**Nutritiouz** é o TCC de um aplicativo de apoio nutricional que une, numa só plataforma,
**usuário/paciente + nutricionista + Inteligência Artificial**. O diferencial frente a apps de
contagem calórica é a **integração nativa de nutricionista e IA**.

**Natureza do trabalho:** o sistema em **Go + Angular é um MVP** (protótipo funcional) usado
para **apresentar/demonstrar** o projeto. O **TCC será escrito em formato de artigo** — texto
enxuto, com estrutura de artigo acadêmico (não monografia longa).

## Fonte de verdade

Antes de escrever qualquer parte do TCC, leia o documento consolidado do domínio:

- **`docs/projeto-nutritiouz.md`** — fonte de verdade do domínio. Reúne visão geral, problema,
  pesquisa de mercado, público-alvo, **tabela de funcionalidades com status real
  (implementado/parcial/futuro)**, uso de IA, arquitetura, modelo de dados, mapa
  conceito→capítulo e trabalhos futuros.

Fontes primárias (conceito, em `docs/`): `Objetivo.md`, `TCC - App Nutricional - Notes.md` e
`pesquisa-mercado-concorrentes-2026.md` (levantamento de 25 concorrentes com fontes, out/2026).

Documentação técnica (quando o capítulo for de metodologia/arquitetura):
`docs/backend-architecture.md`, `docs/guidelines-frontend.md`, `docs/guidelines-database.md`.

## Como ajudar a escrever o TCC

1. **Comece pelo `docs/projeto-nutritiouz.md`** e use a tabela "Mapa Conceito → Seção do
   artigo" para localizar o conteúdo da seção pedida.
2. **Formato = artigo acadêmico** (não monografia). Estrutura típica, mantendo o texto enxuto:
   Resumo/Abstract · Introdução · Referencial teórico/Trabalhos relacionados · Materiais e
   métodos · Resultados e discussão · Considerações finais/Trabalhos futuros. Objetivos
   específicos e pesquisa de mercado costumam ser parágrafos dentro de Introdução/Referencial,
   não seções próprias.
3. **O sistema é um MVP:** na seção de métodos/resultados, descreva-o como protótipo funcional
   usado para demonstrar o projeto.
4. **Idioma e tom:** português (pt-BR), registro formal acadêmico.
5. **Pesquisa de mercado:** cite DietBox, WebDiet, Nutrio e MyFitnessPal/Cal AI como
   referencial e a Fitlab como trabalho relacionado mais próximo, destacando que o diferencial
   do Nutritiouz é IA voltada ao paciente + vínculo nativo com o próprio nutricionista (tabela
   resumida na seção 3 do doc; detalhes e fontes em `pesquisa-mercado-concorrentes-2026.md`).

## Regra de precisão (importante)

Antes de descrever uma funcionalidade como pronta, **confira o status na tabela da seção 5 de
`docs/projeto-nutritiouz.md`** (ou no código). Distinga claramente o que está **implementado**
(✅), **parcial** (🟡) e **proposto/futuro** (🔭). Não afirme como concluído algo marcado como
futuro — descreva-o como proposta/trabalho futuro. Em caso de dúvida sobre um detalhe técnico
(endpoint, entidade, fluxo), verifique no código antes de afirmar.
