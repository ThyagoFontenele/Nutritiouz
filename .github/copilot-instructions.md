# Copilot Instructions — Nutritiouz

## Angular Component Structure

### Sempre use arquivos separados para template e estilos

Todo componente Angular **deve** ser criado com 3 arquivos distintos:

- `nome.component.ts` — lógica do componente
- `nome.component.html` — template HTML
- `nome.component.scss` — estilos SCSS

Use `templateUrl` e `styleUrl` no decorator `@Component`:

```typescript
@Component({
  selector: 'app-example',
  templateUrl: './example.component.html',
  styleUrl: './example.component.scss',
})
```

### Quando `template` e `styles` inline são permitidos

Somente quando o conteúdo HTML for **extremamente simples** — no máximo 2 ou 3 linhas, como um botão isolado ou um `<ng-content>` vazio. Qualquer template maior do que isso **deve** ser extraído para um arquivo `.html` separado.

### Nunca faça isso

```typescript
// ❌ Proibido para templates com mais de 2-3 linhas
@Component({
  template: `
    <h2 mat-dialog-title>Título</h2>
    <mat-dialog-content>
      ...
    </mat-dialog-content>
  `,
  styles: [`
    .container { display: flex; }
  `],
})
```
