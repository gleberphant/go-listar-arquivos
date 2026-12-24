package golistararquivos

import (
	"log"
	"os"
	"path/filepath"
)

func ListarArquivosPasta(diretorio string, extensao string) []string {

	var listaArquivos []string

	err := filepath.WalkDir(diretorio, func(caminhoArquivo string, infoArquivo os.DirEntry, err error) error {

		// se houver erro retorna vazio
		if err != nil {
			return err
		}

		// ignora arquivos com extensões diferente de html ou tmpl ou se for subdiretorio
		if filepath.Ext(caminhoArquivo) != extensao || infoArquivo.IsDir() {
			return nil
		}

		// Adicionar caminho a lista de arquivos
		listaArquivos = append(listaArquivos, caminhoArquivo)
		return nil
	})

	if err != nil {
		log.Printf("erro ao listar arquivos %s . Error %v", diretorio, err.Error())
		return []string{}
	}

	return listaArquivos
}
