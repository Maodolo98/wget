package downloader

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
)

// RateLimitedReader pour limiter la vitesse de téléchargement
type RateLimitedReader struct {
	reader io.ReadCloser
	limit  int64 // Bytes per second
}

// Variable pour vérifier si le mode arrière-plan est activé
var IsBackgroundMode bool

func (r *RateLimitedReader) Read(p []byte) (n int, err error) {
	start := time.Now()
	n, err = r.reader.Read(p)
	if n > 0 && r.limit > 0 {
		expectedDuration := time.Duration(n) * time.Second / time.Duration(r.limit)
		time.Sleep(expectedDuration - time.Since(start))
	}
	return n, err
}

func (r *RateLimitedReader) Close() error {
	return r.reader.Close()
}

// Résout les chemins relatifs (avec ~)
func ResolvePath(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(homeDir, path[2:]), nil
	}
	return filepath.Abs(path)
}

func DisplayProgressBar(current, total int64, speed float64, timeRemaining time.Duration) {

	if IsBackgroundMode {
		return
	}

	width := 40 // Largeur de la barre de progression
	var percentage float64
	if total > 0 {
		percentage = float64(current) / float64(total) * 100
	}

	// Calcul du nombre de caractères remplis
	completed := int(float64(width) * float64(current) / float64(total))
	if completed > width {
		completed = width
	}

	// Construction de la barre de progression
	bar := strings.Builder{}
	bar.WriteString("[")
	for i := 0; i < width; i++ {
		if i < completed {
			bar.WriteString("█")
		} else if i == completed {
			bar.WriteString("")
		} else {
			bar.WriteString(" ")
		}
	}
	bar.WriteString("]")

	// Effacer la ligne précédente
	fmt.Printf("\033[2K\r")

	// Afficher la barre et les statistiques
	fmt.Printf("%s %.1f%% | %.2f MB/s | Temps restant: %v | %.2f/%.2f MB",
		bar.String(),
		percentage,
		speed,
		timeRemaining.Round(time.Second),
		float64(current)/1024/1024,
		float64(total)/1024/1024,
	)
}

func DownloadFile(url, filepath string, rateLimit int64) error {
	startTime := time.Now()
	log.SetFlags(0)
	log.Printf("Début à %s\n", startTime.Format("2006-01-02 15:04:05"))

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("erreur lors de la création de la requête HTTP : %v", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("erreur lors de la requête HTTP : %v", err)
	}
	defer resp.Body.Close()

	log.Printf("Status %d %s\n", resp.StatusCode, http.StatusText(resp.StatusCode))

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("erreur : statut HTTP %d", resp.StatusCode)
	}
	log.Printf("Fichier sauvegardé sous %s\n", filepath)
	contentLength := resp.ContentLength
	log.Printf("Taille du contenu : %d [~%.2fMB]\n", contentLength, float64(contentLength)/1024/1024)

	out, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("erreur lors de la création du fichier : %v", err)
	}
	defer out.Close()

	contentLength = resp.ContentLength
	reader := resp.Body
	if rateLimit > 0 {
		reader = &RateLimitedReader{reader: resp.Body, limit: rateLimit}
	}

	var totalRead int64
	buf := make([]byte, 32*1024)
	lastUpdate := time.Now()
	var lastTotalRead int64
	updateInterval := time.Millisecond * 100 // Mise à jour plus fréquente pour un affichage fluide

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				return fmt.Errorf("erreur lors de l'écriture dans le fichier : %v", err)
			}
			totalRead += int64(n)

			// Mise à jour des statistiques
			now := time.Now()
			if now.Sub(lastUpdate) >= updateInterval {
				// Calcul de la vitesse en MB/s
				duration := now.Sub(lastUpdate).Seconds()
				bytesPerSecond := float64(totalRead-lastTotalRead) / duration
				speedMBps := bytesPerSecond / 1024 / 1024

				// Calcul du temps restant
				var remainingTime time.Duration
				if contentLength > 0 {
					remainingBytes := contentLength - totalRead
					remainingTime = time.Duration(float64(remainingBytes)/bytesPerSecond) * time.Second
				}

				DisplayProgressBar(totalRead, contentLength, speedMBps, remainingTime)

				lastUpdate = now
				lastTotalRead = totalRead
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("erreur lors du téléchargement : %v", err)
		}
	}

	// Afficher une dernière fois la barre de progression à 100%
	DisplayProgressBar(totalRead, contentLength, 0, 0)
	fmt.Println()

	log.Printf("Téléchargé [%s]\n", url)
	log.Printf("Terminé à %s\n", time.Now().Format("2006-01-02 15:04:05"))
	log.Printf("Durée totale: %v\n", time.Since(startTime).Round(time.Second))
	return nil
}

// Lit les URLs d'un fichier
func ReadUrlsFromFile(filename string) ([]string, error) {
	var urls []string
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		urls = append(urls, strings.TrimSpace(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return urls, nil
}

// Télécharge plusieurs fichiers de manière asynchrone
func DownloadFilesAsync(urls []string, outputDir string, rateLimit int64) {
	var wg sync.WaitGroup
	for _, url := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			filename := filepath.Base(url)
			filepath := filepath.Join(outputDir, filename)
			err := DownloadFile(url, filepath, rateLimit)
			if err != nil {
				log.Printf("Échec du téléchargement pour %s : %v\n", url, err)
			}
		}(url)
	}
	wg.Wait()
	fmt.Println("Tous les téléchargements sont terminés.")
}

// Analyse la limite de vitesse
func ParseRateLimit(rateLimitStr string) (int64, error) {
	unit := rateLimitStr[len(rateLimitStr)-1]
	rate, err := strconv.ParseInt(rateLimitStr[:len(rateLimitStr)-1], 10, 64)
	if err != nil {
		return 0, err
	}

	switch unit {
	case 'k', 'K':
		return rate * 1024, nil
	case 'M':
		return rate * 1024 * 1024, nil
	default:
		return 0, fmt.Errorf("unité inconnue: %v", unit)
	}
}

// Crée un répertoire basé sur le domaine du site web
func CreateOutputDirectory(url string) (string, error) {
	// Extraire le domaine
	domain := strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "http://")
	domain = strings.Split(domain, "/")[0] // Garder uniquement le domaine principal

	// Créer le répertoire
	outputDir, err := ResolvePath(domain)
	if err != nil {
		return "", fmt.Errorf("erreur lors de la résolution du chemin : %v", err)
	}

	err = os.MkdirAll(outputDir, os.ModePerm)
	if err != nil {
		return "", fmt.Errorf("erreur lors de la création du répertoire : %v", err)
	}

	return outputDir, nil
}

func MirrorWebsite(urll string, rateLimit int64, rejectedExtensions, excludedPaths map[string]bool, convertLinks bool) error {
	// Nettoyer le dossier existant avant de commencer
	if err := cleanExistingDirectory(urll); err != nil {
		return err
	}

	// Créer le répertoire de sortie
	outputDir, err := CreateOutputDirectory(urll)
	if err != nil {
		return fmt.Errorf("Erreur lors de la configuration du répertoire de sortie : %v", err)
	}

	// Télécharger la page principale
	htmlFile := filepath.Join(outputDir, "index.html")
	if err := DownloadFile(urll, htmlFile, rateLimit); err != nil {
		return fmt.Errorf("Erreur lors du téléchargement de la page principale : %v", err)
	}

	// Analyser les ressources
	resources, err := ParseResources(htmlFile, rejectedExtensions, excludedPaths)
	if err != nil {
		return fmt.Errorf("Erreur lors de l'analyse des ressources : %v", err)
	}

	// Résoudre l'URL de base
	baseURL, err := url.Parse(urll)
	if err != nil {
		return fmt.Errorf("URL de base invalide : %v", err)
	}

	// Télécharger les ressources en parallèle
	var wg sync.WaitGroup
	for _, resource := range resources {
		// Vérifier si la ressource est dans un dossier http: ou https:
		if isHttpDirectory(resource) {
			continue
		}

		if isExcluded(resource, excludedPaths) {
			log.Printf("Ressource exclue : %s\n", resource)
			continue
		}

		wg.Add(1)
		go func(resource string) {
			defer wg.Done()

			// Résoudre les URLs relatives
			resourceURL, err := baseURL.Parse(resource)
			if err != nil {
				log.Printf("Lien invalide : %s\n", resource)
				return
			}

			// Déterminer le chemin de destination
			var resourcePath string
			if strings.Contains(resource, "/") || strings.Contains(resource, "\\") {
				resourcePath = filepath.Join(outputDir, resource)
			} else {
				resourcePath = filepath.Join(outputDir, filepath.Base(resource))
			}

			// Vérifier à nouveau le chemin de destination
			if isHttpDirectory(resourcePath) {
				log.Printf("Chemin de destination ignoré (http/https) : %s\n", resourcePath)
				return
			}

			// Créer les répertoires nécessaires
			os.MkdirAll(filepath.Dir(resourcePath), os.ModePerm)

			// Télécharger la ressource
			if err := DownloadFile(resourceURL.String(), resourcePath, rateLimit); err != nil {
				log.Printf("Erreur lors du téléchargement de la ressource : %s\n", resource)
			}
		}(resource)
	}
	wg.Wait()

	// Convertir les liens
	if convertLinks {
		if err := ConvertLinks(htmlFile, outputDir); err != nil {
			return fmt.Errorf("Erreur lors de la conversion des liens : %v", err)
		}
	}

	// Traiter le fichier index.html pour supprimer les barres obliques initiales dans les URLs
	if err := ProcessIndexHTML(htmlFile); err != nil {
		return fmt.Errorf("Erreur lors du traitement de index.html : %v", err)
	}

	err = CorrectLinks(htmlFile, outputDir)
	if err != nil {
		return fmt.Errorf("failed to link css files")
	}

	return nil
}

func ProcessIndexHTML(filePath string) error {
	// Lire le contenu du fichier HTML
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("Erreur lors de la lecture de index.html : %v", err)
	}

	// Modifier les URL contenant des barres obliques initiales
	htmlContent := string(content)
	re := regexp.MustCompile(`url\(\s*['"]?/(.*?)['"]?\s*\)`)
	updatedContent := re.ReplaceAllString(htmlContent, `url('$1')`)

	// Écrire les modifications dans le fichier
	if err := os.WriteFile(filePath, []byte(updatedContent), 0644); err != nil {
		return fmt.Errorf("Erreur lors de l'écriture de index.html : %v", err)
	}

	return nil
}

func isExcluded(resource string, excludedPaths map[string]bool) bool {
	// Si la ressource est un chemin absolu ou relatif
	for path := range excludedPaths {
		if strings.Contains(resource, path) {
			return true
		}
	}
	return false
}

// ParseResources analyse les ressources dans un fichier HTML.
func ParseResources(htmlFile string, rejectedExtensions, excludedPaths map[string]bool) ([]string, error) {
	file, err := os.Open(htmlFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	doc, err := html.Parse(file)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de l'analyse du HTML : %v", err)
	}

	var resources []string
	var traverse func(*html.Node)
	traverse = func(node *html.Node) {
		if node.Type == html.ElementNode {
			var attrKey string
			switch node.Data {
			case "a", "link":
				attrKey = "href"
			case "img", "script":
				attrKey = "src"
			case "style":
				// Extraire les URLs des propriétés CSS intégrées
				if node.FirstChild != nil {
					cssContent := node.FirstChild.Data
					extractedUrls := extractUrlsFromCss(cssContent, rejectedExtensions, excludedPaths)
					resources = append(resources, extractedUrls...)
				}
			}

			if attrKey != "" {
				for _, attr := range node.Attr {
					if attr.Key == attrKey {
						// Traiter les fichiers CSS externes
						if node.Data == "link" && attr.Key == "rel" && attr.Val == "stylesheet" {
							resources = append(resources, attr.Val)
						} else {
							resource := attr.Val
							// Vérifier les extensions et exclusions
							if ext := filepath.Ext(resource); rejectedExtensions[ext] {
								continue
							}
							if excludedPaths[resource] {
								continue
							}
							resources = append(resources, resource)
						}
					}
				}
			}
		}

		// Parcourir les enfants récursivement
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			traverse(child)
		}
	}
	traverse(doc)

	return resources, nil
}

// Fonction pour extraire les URLs des styles CSS
func extractUrlsFromCss(cssContent string, rejectedExtensions, excludedPaths map[string]bool) []string {
	var resources []string
	// Regex pour trouver les URLs dans les propriétés CSS
	re := regexp.MustCompile(`url\(['"]?(.*?)['"]?\)`)
	matches := re.FindAllStringSubmatch(cssContent, -1)

	for _, match := range matches {
		if len(match) > 1 {
			resource := match[1]
			// Vérifier les extensions et exclusions
			if ext := filepath.Ext(resource); rejectedExtensions[ext] {
				continue
			}
			if excludedPaths[resource] {
				continue
			}
			resources = append(resources, resource)
		}
	}

	return resources
}

// ConvertLinks convertit les liens dans le fichier HTML pour une visualisation hors ligne.
func ConvertLinks(htmlFile, outputDir string) error {
	file, err := os.ReadFile(htmlFile)
	if err != nil {
		return fmt.Errorf("erreur lors de la lecture du fichier HTML : %v", err)
	}

	content := string(file)
	// Exemple de modification des liens relatifs
	content = strings.ReplaceAll(content, "http://", "offline://")

	newFilePath := filepath.Join(outputDir, "converted_index.html")
	if err := os.WriteFile(newFilePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("erreur lors de l'écriture du fichier converti : %v", err)
	}

	return nil
}

func CorrectLinks(htmlFile, outputDir string) error {

	file, err := os.ReadFile(htmlFile)
	if err != nil {
		return fmt.Errorf("error reading HTML file: %v", err)
	}

	// Convert the file content to a string
	content := string(file)

	// Use a regular expression to find and replace CSS link paths
	// This will match href attributes containing /css and ending with .css
	cssLinkRegex := regexp.MustCompile(`href=["'](/css/)([^"']+\.css)["']`)
	content = cssLinkRegex.ReplaceAllString(content, `href="css/$2"`)

	// Create the full path for the new converted file
	newFilePath := filepath.Join(outputDir, "index.html")

	// Write the modified content to the new file
	if err := os.WriteFile(newFilePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("error writing converted file: %v", err)
	}

	return nil
}

// Vérifie si un chemin contient des dossiers http: ou https:
func isHttpDirectory(path string) bool {
	parts := strings.Split(path, "/")
	for _, part := range parts {
		if part == "http:" || part == "https:" || part == "DanyShaanan.com" || part ==  "cdn.intergient.com"{
			return true
		}
	}

	// Vérification pour les chemins Windows
	winParts := strings.Split(path, "\\")
	for _, part := range winParts {
		if part == "http:" || part == "https:" || part == "DanyShaanan.com"  || part ==  "cdn.intergient.com" {
			return true
		}
	}

	return false
}

// Nouvelle fonction pour supprimer un dossier existant s'il existe
func cleanExistingDirectory(url string) error {
	// Extraire le nom du domaine pour le dossier
	domain := strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "http://")
	domain = strings.Split(domain, "/")[0] // Garder uniquement le domaine principal

	// Vérifier si le dossier existe
	if _, err := os.Stat(domain); !os.IsNotExist(err) {
		// Le dossier existe, on le supprime
		log.Printf("Suppression du dossier existant : %s\n", domain)
		err := os.RemoveAll(domain)
		if err != nil {
			return fmt.Errorf("erreur lors de la suppression du dossier existant : %v", err)
		}
	}
	return nil
}
