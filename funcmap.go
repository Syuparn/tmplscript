package main

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"text/template"

	"github.com/go-sprout/sprout"
	"github.com/go-sprout/sprout/group/all"
)

func funcMap() template.FuncMap {
	handler := sprout.New(sprout.WithGroups(all.RegistryGroup()))
	funcMap := template.FuncMap(handler.Build())

	// add (meta-)functions to describe functions
	// TODO: include built-in funcs
	funcMap["searchFunc"] = searchFunc(funcMap)
	funcMap["docFunc"] = docFunc(funcMap)
	return funcMap
}

func searchFunc(
	funcMap template.FuncMap,
) func(string) []string {
	return func(prefix string) []string {
		keys := []string{}
		for k := range funcMap {
			if strings.HasPrefix(k, prefix) {
				keys = append(keys, k)
			}
		}

		// sort alphabetically
		sort.Strings(keys)

		return keys
	}
}

func docFunc(
	funcMap template.FuncMap,
) func(string) string {
	return func(name string) string {
		rt, ok := findElement(name, funcMap)
		if !ok {
			return fmt.Sprintf("function %s is not defined", name)
		}

		if rt.Kind() != reflect.Func {
			return fmt.Sprintf("%s is not a function", name)
		}

		paramTypes := []string{}
		for i := 0; i < rt.NumIn(); i++ {
			paramTypes = append(paramTypes, rt.In(i).String())
		}

		if rt.IsVariadic() {
			paramTypes[len(paramTypes)-1] = toVariadic(paramTypes[len(paramTypes)-1])
		}

		returnTypes := []string{}
		for i := 0; i < rt.NumOut(); i++ {
			returnTypes = append(returnTypes, rt.Out(i).String())
		}

		paramList := strings.Join(paramTypes, " ")
		returnList := strings.Join(returnTypes, " ")

		if paramList == "" {
			return fmt.Sprintf("%s -> (%s)", name, returnList)
		}
		return fmt.Sprintf("%s %s -> (%s)", name, paramList, returnList)
	}
}

func findElement(
	name string,
	funcMap template.FuncMap,
) (reflect.Type, bool) {
	elem, ok := funcMap[name]
	if ok {
		return reflect.TypeOf(elem), true
	}

	return nil, false
}

func toVariadic(typeStr string) string {
	// replace prefix `[]` to `...` in variadic parameter
	return "..." + strings.TrimPrefix(typeStr, "[]")
}
