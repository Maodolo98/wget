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
	// Définir les drapeaux
	outputFlag := flag.String("O", "", "Nom de fichier pour enregistrer")
	pathFlag := flag.String("P", ".", "Répertoire pour enregistrer les fichiers")
	rateLimitFlag := flag.String("rate-limit", "", "Limite de vitesse de téléchargement (ex: 200k, 2M)")
	inputFlag := flag.String("i", "", "Fichier d'URL à télécharger")
	backgroundFlag := flag.Bool("B", false, "Mode arrière-plan (sans sortie visible)")
	rejectFlag := flag.String("reject", "", "Extensions de fichier à rejeter (ex: jpg,png)")
	excludeFlag := flag.String("X", "", "Chemins à exclure (ex: /css,/assets)")
	convertLinksFlag := flag.Bool("convert-links", false, "Convertir les liens pour une visualisation hors ligne")
	mirrorFlag := flag.Bool("mirror", false, "Mettre en miroir un site web")

	flag.Parse()

	// Initialiser les variables globales
	dwd.IsBackgroundMode = *backgroundFlag

	// Mode arrière-plan
	var logFile *os.File
	var err error
	if dwd.IsBackgroundMode {
		logFile, err = os.Create("wget-log")
		if err != nil {
			log.Fatalf("Erreur lors de la création du fichier journal : %v", err)
		}
		log.SetOutput(logFile)
		defer logFile.Close()
		fmt.Println("La sortie sera écrite dans 'wget-log'.")
	}

	// Résolution du chemin de sortie
	resolvedPath, err := dwd.ResolvePath(*pathFlag)
	if err != nil {
		log.Fatalf("Erreur en résolvant le chemin : %v", err)
	}

	// Parsing de la limite de vitesse
	var rateLimit int64
	if *rateLimitFlag != "" {
		rateLimit, err = dwd.ParseRateLimit(*rateLimitFlag)
		if err != nil {
			log.Fatalf("Limite de vitesse invalide: %v", err)
		}
	}

	// Parsing des extensions rejetées
	rejectedExtensions := map[string]bool{}
	if *rejectFlag != "" {
		for _, ext := range strings.Split(*rejectFlag, ",") {
			ext = strings.ToLower(strings.TrimSpace(ext))
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext // Ajout automatique du point si absent
			}
			rejectedExtensions[ext] = true
		}
	}

	// Parsing des chemins exclus
	excludedPaths := map[string]bool{}
	if *excludeFlag != "" {
		for _, path := range strings.Split(*excludeFlag, ",") {
			excludedPaths[strings.TrimSpace(path)] = true
		}
	}

	// Gestion de l'option --mirror
	if *mirrorFlag {
		args := flag.Args()
		if len(args) < 1 {
			log.Fatal("Veuillez spécifier une URL pour le mode miroir (--mirror)")
		}

		url := args[0]
		err := dwd.MirrorWebsite(url, rateLimit, rejectedExtensions, excludedPaths, *convertLinksFlag)
		if err != nil {
    		log.Fatalf("Erreur lors du mirroring du site web : %v", err)
		}
		return
	}

	// Gestion du fichier d'entrée
	if *inputFlag != "" {
		urls, err := dwd.ReadUrlsFromFile(*inputFlag)
		if err != nil {
			log.Fatalf("Erreur lors de la lecture du fichier d'URL : %v", err)
		}

		// Filtrage des URL rejetées
		filteredUrls := []string{}
		for _, url := range urls {
			if !rejectedExtensions[strings.ToLower(filepath.Ext(url))] {
				filteredUrls = append(filteredUrls, url)
			}
		}

		dwd.DownloadFilesAsync(filteredUrls, resolvedPath, rateLimit)
		return
	}

	// Téléchargement d'une URL unique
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
