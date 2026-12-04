// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package gowsdl

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestElementGenerationDoesntCommentOutStructProperty(t *testing.T) {
	g, err := NewGoWSDL("fixtures/test.wsdl", "myservice", false, true)
	if err != nil {
		t.Error(err)
	}

	resp, err := g.Start()
	if err != nil {
		t.Error(err)
	}

	if strings.Contains(string(resp["types"]), "// this is a comment  GetInfoResult string `xml:\"GetInfoResult,omitempty\"`") {
		t.Error("Type comment should not comment out struct type property")
		t.Error(string(resp["types"]))
	}
}

func TestComplexTypeWithInlineSimpleType(t *testing.T) {
	g, err := NewGoWSDL("fixtures/test.wsdl", "myservice", false, true)
	if err != nil {
		t.Error(err)
	}

	resp, err := g.Start()
	if err != nil {
		t.Fatal(err)
	}
	actual, err := getTypeDeclaration(resp, "GetInfo")
	if err != nil {
		t.Fatal(err)
	}

	expected := `type GetInfo struct {
	XMLName	xml.Name	` + "`" + `xml:"http://www.mnb.hu/webservices/ GetInfo"` + "`" + `

	Id	string	` + "`" + `xml:"Id,omitempty"` + "`" + `
}`
	if actual != expected {
		t.Error("got " + actual + " want " + expected)
	}
}

func TestAttributeRef(t *testing.T) {
	g, err := NewGoWSDL("fixtures/test.wsdl", "myservice", false, true)
	if err != nil {
		t.Error(err)
	}

	resp, err := g.Start()
	if err != nil {
		t.Fatal(err)
	}
	actual, err := getTypeDeclaration(resp, "ResponseStatus")
	if err != nil {
		fmt.Println(string(resp["types"]))
		t.Fatal(err)
	}

	expected := `type ResponseStatus struct {
	Status	[]struct {
		Value	string

		Code	string	` + "`" + `xml:"code,attr,omitempty"` + "`" + `
	}	` + "`" + `xml:"status,omitempty"` + "`" + `

	ResponseCode	string	` + "`" + `xml:"responseCode,attr,omitempty"` + "`" + `
}`
	if actual != expected {
		t.Error("got " + actual + " want " + expected)
	}
}

func TestVboxGeneratesWithoutSyntaxErrors(t *testing.T) {
	files, err := filepath.Glob("fixtures/*.wsdl")
	if err != nil {
		t.Error(err)
	}

	for _, file := range files {
		g, err := NewGoWSDL(file, "myservice", false, true)
		if err != nil {
			t.Error(err)
		}

		resp, err := g.Start()
		if err != nil {
			continue
			//t.Error(err)
		}

		data := new(bytes.Buffer)
		data.Write(resp["header"])
		data.Write(resp["types"])
		data.Write(resp["operations"])
		data.Write(resp["soap"])

		_, err = format.Source(data.Bytes())
		if err != nil {
			fmt.Println(string(data.Bytes()))
			t.Error(err)
		}
	}
}

func TestEnumerationsGeneratedCorrectly(t *testing.T) {
	enumStringTest := func(t *testing.T, fixtureWsdl string, varName string, typeName string, enumString string) {
		g, err := NewGoWSDL("fixtures/"+fixtureWsdl, "myservice", false, true)
		if err != nil {
			t.Error(err)
		}

		resp, err := g.Start()
		if err != nil {
			t.Error(err)
		}

		re := regexp.MustCompile(varName + " " + typeName + " = \"([^\"]+)\"")
		matches := re.FindStringSubmatch(string(resp["types"]))

		if len(matches) != 2 {
			t.Errorf("No match or too many matches found for %s", varName)
		} else if matches[1] != enumString {
			t.Errorf("%s got '%s' but expected '%s'", varName, matches[1], enumString)
		}
	}
	enumStringTest(t, "chromedata.wsdl", "DriveTrainFrontWheelDrive", "DriveTrain", "Front Wheel Drive")
	enumStringTest(t, "vboxweb.wsdl", "SettingsVersionV1_14", "SettingsVersion", "v1_14")

}

func getTypeDeclaration(resp map[string][]byte, name string) (string, error) {
	source, err := format.Source([]byte(string(resp["header"]) + string(resp["types"])))
	if err != nil {
		return "", err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "myservice.go", string(source), parser.DeclarationErrors)
	if err != nil {
		return "", err
	}
	o := f.Scope.Lookup(name)
	if o == nil {
		return "", errors.New("type " + name + " is missing")
	}
	var buf bytes.Buffer
	buf.WriteString(o.Kind.String())
	buf.WriteString(" ")
	err = printer.Fprint(&buf, fset, o.Decl)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

const includeTestWSDL = `<definitions name="Inc" targetNamespace="http://example.com/inc" xmlns="http://schemas.xmlsoap.org/wsdl/" xmlns:tns="http://example.com/inc">
	<types>
		<schema targetNamespace="http://example.com/inc" xmlns="http://www.w3.org/2001/XMLSchema">
			<include schemaLocation="%s"/>
		</schema>
	</types>
</definitions>`

const includeTestXSD = `<schema targetNamespace="http://example.com/inc" xmlns="http://www.w3.org/2001/XMLSchema">
	<element name="Thing" type="string"/>
</schema>`

func writeIncludeFixture(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSchemaLocationInsideWSDLDirectory(t *testing.T) {
	dir := t.TempDir()
	writeIncludeFixture(t, filepath.Join(dir, "wsdl", "svc.wsdl"), fmt.Sprintf(includeTestWSDL, "xsd/thing.xsd"))
	writeIncludeFixture(t, filepath.Join(dir, "wsdl", "xsd", "thing.xsd"), includeTestXSD)

	g, err := NewGoWSDL(filepath.Join(dir, "wsdl", "svc.wsdl"), "myservice", false, true)
	if err != nil {
		t.Fatal(err)
	}

	if _, err = g.Start(); err != nil {
		t.Errorf("relative include inside the WSDL directory should resolve: %v", err)
	}
}

func TestSchemaLocationOutsideWSDLDirectoryIsRefused(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(dir, "secret", "thing.xsd")
	writeIncludeFixture(t, outside, includeTestXSD)

	for name, ref := range map[string]string{
		"parent directory": "../secret/thing.xsd",
		"absolute path":    outside,
	} {
		t.Run(name, func(t *testing.T) {
			wsdl := filepath.Join(dir, "wsdl", "svc.wsdl")
			writeIncludeFixture(t, wsdl, fmt.Sprintf(includeTestWSDL, ref))

			g, err := NewGoWSDL(wsdl, "myservice", false, true)
			if err != nil {
				t.Fatal(err)
			}

			if _, err = g.Start(); err == nil {
				t.Error("an include outside the WSDL directory should be refused")
			}
		})
	}
}
