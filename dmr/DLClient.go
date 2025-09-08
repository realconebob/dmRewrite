package dmr

import (
	"net/url"
	"errors"
)

// This file should deal with downloading the file to the system

type DLClient interface {
	SetUrlStr(urlstr string) error
	SetPath(pathstr string) error
	SetUrL(urlobj *url.URL) error

	GetUrl() (string, error)
	GetPath() (string, error)

	Download() error
}


// Base class to reduce code duplication
type DLCBase struct {
	urlobj *url.URL
	path string
}

func InitDLCBase(b *DLCBase, urlobj *url.URL, path *string) error {
	if b == nil {return errors.New("given null base")}

	placeholder := ""
	if path != nil {placeholder = *path}
	// Ternary operators aren't confusing guys. They're quite readable if you've seen them more than once in your life.
	// 	Junior devs abusing them to write unreadable code isn't the programming language's fault, it's the junior dev's fault.
	// 	Not giving me the ternary because some dummy who's only just installed vscode might use it wrong is like telling me I can't
	// 	eat a steak because a baby would choke on it

	(*b).SetPath(placeholder)
	(*b).SetUrL(urlobj)

	return nil;
}

func NewDLCBase(urlobj *url.URL, path *string) (*DLCBase, error) {
	newdlc := new(DLCBase)
	err := InitDLCBase(newdlc, urlobj, path);
	return newdlc, err
}

func (base *DLCBase) SetUrlStr(urlstr string) error {
	if base == nil {return errors.New("given null base")}

	urlobj, err := url.Parse(urlstr)
	if err != nil {return err}
	base.urlobj = urlobj;

	return nil;
}

func (base *DLCBase) SetPath(pathstr string) error {
	if base == nil {return errors.New("given null base")}

	// TODO: sanity checking
	base.path = pathstr
	return nil
}

func (base *DLCBase) SetUrL(urlobj *url.URL) error {
	if base == nil {return errors.New("given null base")}
	if urlobj == nil {return errors.New("refusing to set null url")}

	base.urlobj = urlobj
	return nil
}

func (base *DLCBase) GetUrl() (string, error) {
	if base == nil {return "", errors.New("given null base")}
	return base.urlobj.String(), nil
}
func (base *DLCBase) GetPath() (string, error) {
	if base == nil {return "", errors.New("given null base")}
	return base.path, nil
}

func (base *DLCBase) Download() error {
	if base == nil {return errors.New("given null base")}
	return errors.New("DLCBase can not download. Use a child class")
}



type wgetDLC struct {
	base DLCBase
}

func InitWgetDLC(w *wgetDLC, urlobj *url.URL, path *string) error {
	return InitDLCBase(&w.base, urlobj, path)
}

func NewWgetDLCBase(urlobj *url.URL, path *string) (*wgetDLC, error) {
	newdlc := new(wgetDLC)
	err := InitWgetDLC(newdlc, urlobj, path);
	return newdlc, err
}

func (w *wgetDLC) Download() error {
	return errors.New("this function has yet to be implemented")
}



type goDLC interface {
	DLCBase

	// Not sure if I like Golang anymore with this bs
}

func InitGoDLC(g *goDLC, urlobj *url.URL, path *string) error {
	return InitDLCBase(&g.base, urlobj, path)
}

func NewGoDLCBase(urlobj *url.URL, path *string) (*goDLC, error) {
	newdlc := new(goDLC)
	err := InitGoDLC(newdlc, urlobj, path);
	return newdlc, err
}


func (g *goDLC) Download() error {
	return errors.New("this function has yet to be implemented")
}