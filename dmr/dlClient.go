package dmr

import (
	"net/url"
	"fmt"
	"errors"
)

// This file should deal with downloading the file to the system

type dlClient interface {
	setURL(urlstr string) error
	setPath(pathstr string) error

	getURL() (string, error)
	getPath() (string, error)

	download() error
}


// Base class to reduce code duplication
type dlcBase struct {
	urlobj *url.URL
	path string
}

func (b *dlcBase) setURL(urlstr string) error {
	if b == nil {return errors.New("can't set url on nil dlClient object")}
	if len(urlstr) == 0 {return errors.New("won't set blank url")}

	urlobj, err := url.Parse(urlstr)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		return err
	}

	b.urlobj = urlobj
	return nil
}

func (b *dlcBase) setPath(pathstr string) error {
	if b == nil {return errors.New("can't set path on nil dlClient object")}
	if len(pathstr) == 0 {return errors.New("won't set blank path")}

	// TODO: Do some sanity checking
	b.path = pathstr
	return nil
}

func (b *dlcBase) getURL() (string, error) {
	if b == nil {return "", errors.New("can't get url from nil dlClient object")}
	return b.urlobj.Host, nil
}

func (b *dlcBase) getPath() (string, error) {
	if b == nil {return "", errors.New("can't get path from nil dlClient object")}
	return b.path, nil
}

func (b *dlcBase) download() error {
	return errors.New("dlcBase can not download. Use an extending class")
}



// Defers downloading to wget
type wgetDLC struct {
	base dlcBase
}

func (wg *wgetDLC) setURL(urlstr string) error {
	if wg == nil {return errors.New("can't set url on nil wgetDLC object")}
	return wg.base.setURL(urlstr)
}
func (wg *wgetDLC) setPath(pathstr string) error {
	if wg == nil {return errors.New("can't set path on nil wgetDLC object")}
	return wg.base.setPath(pathstr)
}
func (wg *wgetDLC) getURL() (string, error) {
	if wg == nil {return "", errors.New("can't get url from nil wgetDLC object")}
	return wg.base.getURL()
}
func (wg *wgetDLC) getPath() (string, error) {
	if wg == nil {return "", errors.New("can't get path from nil wgetDLC object")}
	return wg.base.getPath()
}

func (wg *wgetDLC) download() error {
	if wg == nil {return errors.New("can't download via nil wgetDLC object")}

	// TODO: Implement this

	return errors.New("this function has yet to be implemented")
}



// Downloads via go std library
type goDLC struct {
	base dlcBase
}

func (gd *goDLC) setURL(urlstr string) error {
	if gd == nil {return errors.New("can't set url on nil goDLC object")}
	return gd.base.setURL(urlstr)
}
func (gd *goDLC) setPath(pathstr string) error {
	if gd == nil {return errors.New("can't set path on nil goDLC object")}
	return gd.base.setPath(pathstr)
}
func (gd *goDLC) getURL() (string, error) {
	if gd == nil {return "", errors.New("can't get url from nil goDLC object")}
	return gd.base.getURL()
}
func (gd *goDLC) getPath() (string, error) {
	if gd == nil {return "", errors.New("can't get path from nil goDLC object")}
	return gd.base.getPath()
}

func (gd *goDLC) download() error {
	if gd == nil {return errors.New("can't download via nil goDLC object")}

	// TODO: Implement this

	return errors.New("this function has yet to be implemented")
}
