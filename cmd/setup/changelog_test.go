package main

import "testing"

func TestReleasesSince(t *testing.T) {
	if len(releasesSince("2.4.1")) != 33 || releasesSince("2.4.1")[0].Version != "3.4.1" {
		t.Fatalf("desde 2.4.1 debe mostrar 3.4.1, 3.4.0, 3.3.0, 3.2.2, 3.2.1, 3.2.0, 3.1.0, 3.0.1, 3.0.0, 2.10.3, 2.10.2, 2.10.1, 2.10.0, 2.9.0, 2.8.2, 2.8.1, 2.8.0, 2.7.5, 2.7.4, 2.7.3, 2.7.2, 2.7.1, 2.7.0, 2.6.9, 2.6.8, 2.6.7, 2.6.6, 2.6.5, 2.6.4, 2.6.3, 2.6.2, 2.6.0 y 2.5.0: %+v", releasesSince("2.4.1"))
	}
	if len(releasesSince("2.2.2")) != 35 {
		t.Fatalf("desde 2.2.2 debe mostrar 2.3.0, 2.4.1, 2.5.0 y 2.6.0")
	}
	if len(releasesSince("")) != len(releases) || len(releasesSince("raro")) != len(releases) {
		t.Fatal("sin versión conocida se muestran todas")
	}
	if len(releasesSince("3.4.1")) != 0 || len(releasesSince("3.5")) != 0 {
		t.Fatal("la misma versión o una más nueva no tiene cambios")
	}
	if !newer("2.10.0", "2.9.5") || newer("2.4", "2.4.0") {
		t.Fatal("comparación de versiones incorrecta")
	}
}
