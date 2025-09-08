package testing

import (
	"testing"
	"github.com/realconebob/dmRewrite/dmr"
)

func dlcBase_sng(base dmr.DLClient, t *testing.T) {
	// base.SetUrl()
	// base.SetPath();
	t.Errorf("this test has yet to be implemented")
}

func dlcBase_errors(base dmr.DLClient, t *testing.T) {
	t.Errorf("this test has yet to be implemented")
}

func Test_dlcBase_sng(t *testing.T) {
	base, err := dmr.NewDLCBase(nil, nil)
	if err != nil {t.Errorf("base is null")}
	dlcBase_sng(base, t);
}


func Test_dlcBase_errors(t *testing.T) {
	base, err := dmr.NewDLCBase(nil, nil)
	if err != nil {t.Errorf("base is null")}
	dlcBase_errors(base, t);
}




func Test_wgetDLC_parity(t *testing.T) {
	base, err := dmr.NewWgetDLCBase(nil, nil);
	if err != nil {t.Errorf("base is null")}

	dlcBase_sng(base, t);
	dlcBase_errors(base, t);
}

func Test_wgetDLC_download(t *testing.T) {
	t.Errorf("this test has yet to be implemented")
}



func Test_goDLC_parity(t *testing.T) {
	t.Errorf("this test has yet to be implemented")
}

func Test_goDLC_download(t *testing.T) {
	t.Errorf("this test has yet to be implemented")
}