package routers

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	beego "github.com/beego/beego/v2/server/web"
	"gopkg.in/yaml.v3"
)

// TestSwaggerCoincideConLasRutas comprueba que swagger.yml, con el que se
// registra el API en WSO2, documente exactamente las rutas publicadas.
func TestSwaggerCoincideConLasRutas(t *testing.T) {
	contenido, err := os.ReadFile("../swagger/swagger.yml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		BasePath string                    `yaml:"basePath"`
		Paths    map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(contenido, &doc); err != nil {
		t.Fatal(err)
	}
	var documentadas []string
	for ruta, metodos := range doc.Paths {
		for metodo := range metodos {
			documentadas = append(documentadas, strings.ToUpper(metodo)+" "+doc.BasePath+ruta)
		}
	}

	parametro := regexp.MustCompile(`:(\w+)`)
	var publicadas []string
	arbol := beego.PrintTree()["Data"].(beego.M)
	for metodo, rutas := range arbol {
		for _, ruta := range *rutas.(*[][]string) {
			if strings.HasPrefix(ruta[0], doc.BasePath+"/") {
				publicadas = append(publicadas, metodo+" "+parametro.ReplaceAllString(ruta[0], "{$1}"))
			}
		}
	}

	sort.Strings(documentadas)
	sort.Strings(publicadas)
	if len(publicadas) == 0 {
		t.Fatal("no se encontraron rutas publicadas")
	}
	if a, b := strings.Join(publicadas, "\n"), strings.Join(documentadas, "\n"); a != b {
		t.Errorf("rutas publicadas:\n%s\n\nrutas en swagger.yml:\n%s", a, b)
	}
}
