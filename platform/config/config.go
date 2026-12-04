package config

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/caarlos0/env/v11"
)

// Load parses the environment into a new T and validates it. T must be a
// struct.
//
// The environment is parsed with one call of github.com/caarlos0/env/v11, so
// every missing and malformed variable is reported, not only the first one.
// Then Validate() error is called on T and on every nested section that
// has it. It is not called for a section when a variable in it or in its
// nested sections is missing, empty or malformed, so a problem anywhere also
// skips Validate of T.
//
// On failure, Load returns the zero T and one error that lists every problem
// on its own line, each starting with the variable name. The error is built
// with [errors.Join], so [errors.As] finds the underlying errors, such as
// [env.VarIsNotSetError].
func Load[T any]() (T, error) {
	var zero T
	environment := environ()

	var cfg T
	parseErr := env.ParseWithOptions(&cfg, env.Options{Environment: environment})

	var agg env.AggregateError
	if parseErr != nil && !errors.As(parseErr, &agg) {
		return zero, parseErr
	}

	tree := walk(reflect.ValueOf(&cfg).Elem())

	problems := make([]error, 0, len(agg.Errors))
	cursor := 0
	for _, err := range agg.Errors {
		p := tree.attribute(err, &cursor, environment)
		problems = append(problems, p.err)
		switch {
		case p.leaf != nil:
			p.leaf.section.markFailed()
		case !p.attributed:
			// The struct itself is broken (for example a type without a
			// parser): validation would only add noise.
			tree.root.markFailed()
		}
	}

	for _, s := range tree.sections {
		if s.failed {
			continue
		}
		v, ok := reflect.TypeAssert[validator](s.value.Addr())
		if !ok {
			continue
		}
		if err := v.Validate(); err != nil {
			problems = append(problems, withPrefix(s.prefix, err)...)
		}
	}

	if len(problems) > 0 {
		return zero, errors.Join(problems...)
	}
	return cfg, nil
}

// validator is implemented by a configuration section that checks its values
// after parsing. Messages name the variables without the section prefix, for
// example "ADDR: must be host:port"; Load adds the prefix the service set
// with envPrefix. Several problems are returned with errors.Join.
type validator interface {
	Validate() error
}

func environ() map[string]string {
	m := make(map[string]string)
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		m[k] = v
	}
	return m
}

// section is a struct inside the root config, the root included, with the
// prefix env applies to its fields.
type section struct {
	value  reflect.Value
	prefix string
	parent *section
	failed bool
}

func (s *section) markFailed() {
	for ; s != nil; s = s.parent {
		s.failed = true
	}
}

// leaf is a field that env reads from a variable.
type leaf struct {
	section *section
	field   reflect.StructField
	key     string
}

type tree struct {
	root     *section
	sections []*section // depth-first, parents before children
	leaves   []*leaf    // in the order env visits them
}

// walk lists the sections and leaves of a parsed config in the order env
// visits them, mirroring its traversal for a struct that starts as a zero
// value: unnamed struct types are descended into; a named struct field is
// read as a value if it has an env tag and is then descended into; a pointer
// is descended into only when it has the init option.
func walk(root reflect.Value) *tree {
	t := &tree{}
	t.root = t.addSection(root, "", nil)
	return t
}

func (t *tree) addSection(v reflect.Value, prefix string, parent *section) *section {
	s := &section{value: v, prefix: prefix, parent: parent}
	t.sections = append(t.sections, s)
	t.walkFields(s, v, prefix)
	return s
}

func (t *tree) walkFields(s *section, v reflect.Value, prefix string) {
	typ := v.Type()
	for i := range typ.NumField() {
		sf := typ.Field(i)
		fv := v.Field(i)
		if !fv.CanSet() {
			continue
		}
		childPrefix := prefix + sf.Tag.Get("envPrefix")

		if fv.Kind() == reflect.Struct && fv.Type().Name() == "" {
			t.walkFields(s, fv, childPrefix)
			continue
		}

		key, opts := splitTag(sf.Tag.Get("env"))
		if key == "-" || slices.Contains(opts, "-") {
			continue
		}
		if key != "" {
			t.leaves = append(t.leaves, &leaf{section: s, field: sf, key: prefix + key})
		}

		switch {
		case fv.Kind() == reflect.Struct:
			t.addSection(fv, childPrefix, s)
		case fv.Kind() == reflect.Pointer && slices.Contains(opts, "init") &&
			!fv.IsNil() && fv.Elem().Kind() == reflect.Struct:
			t.addSection(fv.Elem(), childPrefix, s)
		}
	}
}

func splitTag(tag string) (key string, opts []string) {
	parts := strings.Split(tag, ",")
	return parts[0], parts[1:]
}

// problem is one env error, attributed to a variable when possible.
type problem struct {
	err        error // starts with the variable name when attributed
	leaf       *leaf // the field of the variable, if found
	attributed bool  // the error belongs to a variable
}

// attribute turns an env error into a line that starts with the variable
// name. cursor is the index of the leaf after the one of the previous parse
// error: env reports errors in field order.
func (t *tree) attribute(err error, cursor *int, environment map[string]string) problem {
	var (
		notSet   env.VarIsNotSetError
		empty    env.EmptyVarError
		fileErr  env.LoadFileContentError
		parseErr env.ParseError
	)
	switch {
	case errors.As(err, &notSet):
		return problem{varError(notSet.Key, "required variable is not set", err), t.leafByKey(notSet.Key), true}
	case errors.As(err, &empty):
		return problem{varError(empty.Key, "must not be empty", err), t.leafByKey(empty.Key), true}
	case errors.As(err, &fileErr):
		msg := fmt.Sprintf("cannot read file %q: %v", fileErr.Filename, fileErr.Err)
		return problem{varError(fileErr.Key, msg, err), t.leafByKey(fileErr.Key), true}
	case errors.As(err, &parseErr):
		l := t.parseErrorLeaf(parseErr, cursor, environment)
		if l == nil {
			return problem{err: err}
		}
		return problem{varError(l.key, "invalid value: "+parseCause(parseErr).Error(), err), l, true}
	default:
		return problem{err: err}
	}
}

// parseCause returns the error of the value parser. env wraps the errors of
// its own parsers in a ParseValueError ("unable to parse duration: ..."),
// which only repeats what the field type already says.
func parseCause(pe env.ParseError) error {
	var pve env.ParseValueError
	if errors.As(pe.Err, &pve) && pve.Err != nil {
		return pve.Err
	}
	return pe.Err
}

func (t *tree) leafByKey(key string) *leaf {
	for _, l := range t.leaves {
		if l.key == key {
			return l
		}
	}
	return nil
}

// parseErrorLeaf finds the field of a parse error. env names only the Go
// field, and several sections can have a field with the same name and type
// (GRPC_SHUTDOWN_TIMEOUT and ADMIN_GRPC_SHUTDOWN_TIMEOUT are both
// ShutdownTimeout). The field is the first candidate that, parsed on its
// own, gives the same error, value included. Every candidate is checked, even
// a single one: env also parses fields the walk does not list (fields in
// slices of structs, a field with envDefault and no key), and their errors
// must not get the name of another variable. Without a match, nil is
// returned and the error of env is reported as it is. When such a field and
// a candidate hold the same bad value, their errors cannot be told apart and
// the candidate's name is used; that variable does hold the value.
func (t *tree) parseErrorLeaf(pe env.ParseError, cursor *int, environment map[string]string) *leaf {
	var candidates []int
	for i := *cursor; i < len(t.leaves); i++ {
		f := t.leaves[i].field
		if f.Name == pe.Name && f.Type == pe.Type {
			candidates = append(candidates, i)
		}
	}

	for _, i := range candidates {
		if failsAlone(t.leaves[i], pe, environment) {
			*cursor = i + 1
			return t.leaves[i]
		}
	}
	return nil
}

// failsAlone parses a struct that has only the leaf's field, with the same
// tag and prefix, and reports whether that gives the parse error want.
func failsAlone(l *leaf, want env.ParseError, environment map[string]string) bool {
	typ := reflect.StructOf([]reflect.StructField{{Name: l.field.Name, Type: l.field.Type, Tag: l.field.Tag}})
	v := reflect.New(typ).Interface()
	err := env.ParseWithOptions(v, env.Options{Environment: environment, Prefix: l.prefix()})
	var got env.ParseError
	return errors.As(err, &got) && got.Error() == want.Error()
}

// prefix returns the prefix env applied to the leaf: its key without the
// key in its own tag.
func (l *leaf) prefix() string {
	own, _ := splitTag(l.field.Tag.Get("env"))
	return strings.TrimSuffix(l.key, own)
}

// fieldError is one problem with one variable.
type fieldError struct {
	key string
	msg string
	err error
}

func varError(key, msg string, err error) error {
	return &fieldError{key: key, msg: msg, err: err}
}

func (e *fieldError) Error() string { return e.key + ": " + e.msg }

func (e *fieldError) Unwrap() error { return e.err }

// prefixedError is an error of Validate with the section prefix added to
// every line.
type prefixedError struct {
	prefix string
	err    error
}

func (e *prefixedError) Error() string {
	lines := strings.Split(e.err.Error(), "\n")
	for i, line := range lines {
		lines[i] = e.prefix + line
	}
	return strings.Join(lines, "\n")
}

func (e *prefixedError) Unwrap() error { return e.err }

// withPrefix splits an error made with errors.Join into its parts and adds
// the prefix to each of them. Any other error keeps its own text and gets
// the prefix as a whole.
func withPrefix(prefix string, err error) []error {
	if parts, ok := joinedParts(err); ok {
		var out []error
		for _, e := range parts {
			out = append(out, withPrefix(prefix, e)...)
		}
		return out
	}
	if prefix == "" {
		return []error{err}
	}
	return []error{&prefixedError{prefix: prefix, err: err}}
}

// joinedParts returns the parts of an error made with errors.Join. Other
// errors with several wrapped errors, such as fmt.Errorf with two %w, have
// text of their own; they are recognised because their text is not the texts
// of the parts joined with newlines.
func joinedParts(err error) ([]error, bool) {
	multi, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return nil, false
	}
	parts := multi.Unwrap()
	msgs := make([]string, len(parts))
	for i, p := range parts {
		msgs[i] = p.Error()
	}
	if err.Error() != strings.Join(msgs, "\n") {
		return nil, false
	}
	return parts, true
}
