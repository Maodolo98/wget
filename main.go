package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	dwd "wget/downloader"
)

func main() {
	outputFlag := flag.String("O", "", "Nom de fichier pour enregistrer")
	pathFlag := flag.String("P", ".", "Répertoire pour enregistrer les fichiers")
	rateLimitFlag := flag.String("rate-limit", "", "Limite de vitesse de téléchargement (ex: 200k, 2M)")
	inputFlag := flag.String("i", "", "Fichier d'URL à télécharger")
	backgroundFlag := flag.Bool("B", false, "Mode arrière-plan (sans sortie visible)")
	rejectFlag := flag.String("reject", "", "Extensions de fichier à rejeter (ex: jpg,png)")

	flag.Parse()
	
	dwd.IsBackgroundMode = *backgroundFlag

	var logFile *os.File
	var err error
	if dwd.IsBackgroundMode {
		logFile, err = os.Create("wget-log")
		if err != nil {
			log.Fatalf("Erreur lors de la création du fichier journal : %v", err)
		}
		defer logFile.Close()
		log.SetOutput(logFile)
		fmt.Println("La sortie sera écrite dans 'wget-log'.")
	}

	resolvedPath, err := dwd.ResolvePath(*pathFlag)
	if err != nil {
		log.Fatalf("Erreur en résolvant le chemin : %v", err)
	}

	var rateLimit int64
	if *rateLimitFlag != "" {
		rateLimit, err = dwd.ParseRateLimit(*rateLimitFlag)
		if err != nil {
			log.Fatalf("Limite de vitesse invalide: %v", err)
		}
	}

	rejectedExtensions := map[string]bool{}
	if *rejectFlag != "" {
		for _, ext := range strings.Split(*rejectFlag, ",") {
			rejectedExtensions[strings.ToLower(strings.TrimSpace(ext))] = true
		}
	}

	if *inputFlag != "" {
		urls, err := dwd.ReadUrlsFromFile(*inputFlag)
		if err != nil {
			log.Fatalf("Erreur lors de la lecture du fichier d'URL : %v", err)
		}
		filteredUrls := []string{}
		for _, url := range urls {
			if !rejectedExtensions[strings.ToLower(filepath.Ext(url))] {
				filteredUrls = append(filteredUrls, url)
			}
		}
		dwd.DownloadFilesAsync(filteredUrls, resolvedPath, rateLimit)
		return
	}

	args := flag.Args()
	if len(args) < 1 {
		log.Fatal("Veuillez spécifier une URL à télécharger")
	}

	url := args[0]
	if rejectedExtensions[strings.ToLower(filepath.Ext(url))] {
		log.Printf("Exclusion du téléchargement : %s\n", url)
		return
	}

	filename := *outputFlag
	if filename == "" {
		filename = filepath.Base(url)
	}
	filepath := filepath.Join(resolvedPath, filename)

	if err := dwd.DownloadFile(url, filepath, rateLimit); err != nil {
		log.Fatalf("Téléchargement échoué : %v", err)
	}
}
