package cuigo

/*
#include "shim.h"
extern void cuigoGoEvent(int node_index, int event_type, int ival, float fval, char *sval);
*/
import "C"

import "strconv"

var currentUI *UI

//export cuigoGoEvent
func cuigoGoEvent(index C.int, eventType C.int, ival C.int, fval C.float, sval *C.char) {
	ui := currentUI
	if ui == nil {
		return
	}
	cfg, ok := ui.bindings[int(index)]
	if !ok {
		return
	}
	switch int(eventType) {
	case 0: // CUIGO_EV_CLICK
		if cfg.onClick != nil {
			cfg.onClick()
		}
	case 1: // CUIGO_EV_CHANGED
		if cfg.onChange != nil {
			cfg.onChange(Change{
				Int:   int(ival),
				Float: float32(fval),
				Bool:  ival != 0,
			})
		}
	case 2: // CUIGO_EV_TEXT
		if cfg.onText != nil {
			text := ""
			if sval != nil {
				text = C.GoString(sval)
			}
			cfg.onText(text)
		}
	case 3: // CUIGO_EV_DOUBLE
		if cfg.onChange != nil {
			var d float64
			if sval != nil {
				d, _ = strconv.ParseFloat(C.GoString(sval), 64)
			}
			cfg.onChange(Change{Float64: d})
		}
	case 4: // CUIGO_EV_TAB_CLOSE
		if cfg.onTabClose != nil {
			cfg.onTabClose(int(ival))
		}
	case 5: // CUIGO_EV_TAB_MOVE
		if cfg.onTabMove != nil {
			cfg.onTabMove(int(ival), int(fval))
		}
	case 6: // CUIGO_EV_CANVAS
		if cfg.onCanvas != nil {
			text := ""
			if sval != nil {
				text = C.GoString(sval)
			}
			cfg.onCanvas(text)
		}
	}
}
