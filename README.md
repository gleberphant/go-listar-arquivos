# go-listar-arquivos

[![Go Reference](https://pkg.go.dev/badge/github.com/gleberphant/go-listar-arquivos.svg)](https://pkg.go.dev/github.com/gleberphant/go-listar-arquivos)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](license)

Pacote Go simples e sem dependências externas para listar recursivamente arquivos de uma extensão específica em um diretório.

## Instalação

```bash
go get github.com/gleberphant/go-listar-arquivos
```

## Uso

```go
package main

import (
	"fmt"

	golistararquivos "github.com/gleberphant/go-listar-arquivos"
)

func main() {
	arquivos := golistararquivos.ListarArquivosPasta("./templates", ".html")

	for _, arquivo := range arquivos {
		fmt.Println(arquivo)
	}
}
```

## API

### `ListarArquivosPasta(diretorio string, extensao string) []string`

Percorre recursivamente o diretório informado (usando `filepath.WalkDir`) e retorna uma lista com os caminhos de todos os arquivos que possuem exatamente a extensão especificada. Subdiretórios são ignorados.

#### Parâmetros

| Parâmetro   | Tipo     | Descrição                                                                 |
| ----------- | -------- | ------------------------------------------------------------------------- |
| `diretorio` | `string` | Caminho do diretório raiz onde a busca será realizada.                    |
| `extensao`  | `string` | Extensão desejada **incluindo o ponto** (ex.: `".html"`, `".tmpl"`, `".go"`). |

#### Retorno

- `[]string`: slice contendo o caminho de cada arquivo encontrado.
- Em caso de erro ao percorrer o diretório, o erro é registrado via `log.Printf` e a função retorna um slice vazio (`[]string{}`).

## Requisitos

- Apenas biblioteca padrão do Go (sem dependências externas).

## Licença

Distribuído sob a licença MIT. Veja o arquivo [license](license) para mais detalhes.
