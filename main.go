//go:generate go run main.go
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"log"
	"os"
	"reflect"
	"strings"

	"golang.org/x/tools/go/packages"
)

var (
	funcName = flag.String("func-name", "CalculateChecksum", "The name of the checksum function to generate.")
)

func main() {
	flag.Parse()

	cfg := &packages.Config{
		Mode:  packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports | packages.NeedDeps | packages.NeedTypes | packages.NeedTypesSizes | packages.NeedSyntax | packages.NeedTypesInfo,
		Tests: false,
	}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		log.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		log.Fatal("packages contain errors")
	}

	var funcs []string
	var pkgName string
	for _, pkg := range pkgs {
		pkgName = pkg.Name
		for _, file := range pkg.Syntax {
			// Skip the generated file
			if getFileName(pkg.Fset, file) == "checksum.go" {
				continue
			}

			for _, decl := range file.Decls {
				genDecl, ok := decl.(*ast.GenDecl)
				if !ok {
					continue
				}
				if genDecl.Tok != token.TYPE {
					continue
				}

				for _, spec := range genDecl.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}

					structType, ok := typeSpec.Type.(*ast.StructType)
					if !ok {
						continue
					}

					if !hasChecksumAnnotation(genDecl.Doc) {
						continue
					}

					if functionExists(pkg, typeSpec.Name.Name, *funcName) {
						continue
					}

					funcs = append(funcs, generateChecksumFunc(typeSpec.Name.Name, structType, *funcName, pkg.TypesInfo))
				}
			}
		}
	}

	if len(funcs) > 0 {
		code := generateFile(funcs, pkgName)
		err := os.WriteFile("checksum.go", []byte(code), 0644)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Generated checksum.go")
	}
}

func getFileName(fset *token.FileSet, file *ast.File) string {
	return fset.File(file.Pos()).Name()
}

func hasChecksumAnnotation(commentGroup *ast.CommentGroup) bool {
	if commentGroup == nil {
		return false
	}
	for _, comment := range commentGroup.List {
		if strings.HasPrefix(comment.Text, "// @checksum") {
			return true
		}
	}
	return false
}

func hasChecksumFieldAnnotation(field *ast.Field) bool {
	if field.Tag == nil {
		return false
	}
	tag := reflect.StructTag(field.Tag.Value[1 : len(field.Tag.Value)-1])
	_, ok := tag.Lookup("checksum")
	return ok
}

func functionExists(pkg *packages.Package, structName, funcName string) bool {
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}

			if funcDecl.Name.Name == funcName && funcDecl.Recv != nil && len(funcDecl.Recv.List) > 0 {
				if starExpr, ok := funcDecl.Recv.List[0].Type.(*ast.StarExpr); ok {
					if ident, ok := starExpr.X.(*ast.Ident); ok {
						if ident.Name == structName {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

func generateChecksumFunc(structName string, structType *ast.StructType, funcName string, info *types.Info) string {
	var body bytes.Buffer
	body.WriteString(fmt.Sprintf("func (s *%s) %s() Checksum {\n", structName, funcName))
	body.WriteString("\th := crc32.NewIEEE()\n")

	for _, field := range structType.Fields.List {
		if field.Names != nil && field.Names[0].IsExported() && hasChecksumFieldAnnotation(field) {
			fieldName := field.Names[0].Name
			fieldType := info.TypeOf(field.Type)

			// Check if the field has a checksum function
			if hasChecksumMethod(fieldType, funcName) {
				body.WriteString(fmt.Sprintf("\th.Write(s.%s.%s())\n", fieldName, funcName))
			} else {
				body.WriteString(fmt.Sprintf("\tfmt.Fprintf(h, \"%%T:%%v\", s.%s, s.%s)\n", fieldName, fieldName))
			}
		}
	}

	body.WriteString("\treturn Checksum(h.Sum(nil))\n")
	body.WriteString("}\n")

	return body.String()
}

func hasChecksumMethod(t types.Type, funcName string) bool {
	if ptr, ok := t.Underlying().(*types.Pointer); ok {
		t = ptr.Elem()
	}
	if named, ok := t.(*types.Named); ok {
		for i := 0; i < named.NumMethods(); i++ {
			method := named.Method(i)
			if method.Name() == funcName {
				sig := method.Type().(*types.Signature)
				if sig.Params().Len() == 0 && sig.Results().Len() == 1 {
					if res, ok := sig.Results().At(0).Type().(*types.Named); ok {
						if res.Obj().Name() == "Checksum" {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

func generateFile(funcs []string, pkgName string) string {
	var code bytes.Buffer
	code.WriteString(fmt.Sprintf("package %s\n\n", pkgName))
	code.WriteString("import (\n")
	code.WriteString("\t\"bytes\"\n")
	code.WriteString("\t\"fmt\"\n")
	code.WriteString("\t\"hash/crc32\"\n")
	code.WriteString(")\n\n")

	code.WriteString("type Checksum []byte\n\n")
	code.WriteString("func (c Checksum) Equals(other Checksum) bool {\n")
	code.WriteString("\treturn bytes.Equal(c, other)\n")
	code.WriteString("}\n\n")

	for _, f := range funcs {
		code.WriteString(f)
	}

	return code.String()
}
