<img src="icon/HFProp-icon-256.png" width="128" align="right" alt="HF Propagation - AD8MP icon">

# HF Propagation - AD8MP — HF Ionospheric Ray Tracer

A stand-alone Windows program that shows what happens to a radio wave leaving an amateur radio station: how it refracts and reflects in the D, E, F1 and F2 layers, hops off the ground, gets absorbed, ducts between layers, goes once around the world, or escapes into space.

By David M Peterson, AD8MP.

## Features
- 2-D Haselgrove ray tracing (RK4) through a Chapman-layer ionosphere that varies along the great-circle path with the real sun position: day, grey line and night.
- foF2 from a sun-position + solar-flux model, from your own foF2 / MUF(3000)F2 values, or from live ionosondes (prop.kc2g.com / GIRO) with solar flux and Kp from NOAA SWPC.
- Fan of take-off angles, single ray, or every band from 160 m to 6 m; dipole-height lobe angle; best take-off angle to a target grid.
- Signal strength at each landing (dBm, S-units, SNR) from power, antenna gains, path spreading, absorption, ground losses and ITU-R P.372 noise.
- Optional F2 effects, each on/off: F2 winter anomaly and post-sunset (pre-reversal) enhancement.
- Built-in Help (F1): every calculation with its sources, all fields and terms, how to use it, ionospheric ducting, and About.
- Metric (km) or imperial (miles) for every distance and height.
- Named setups saved to a `settings` folder beside the program; it always opens with the last one saved.
- Globe cross-section (rotatable by dragging the rim) and unrolled distance × height views, world map with terminator and landing points, sporadic-E cloud, MUF/LUF tracing.

## Download
`HFPropagation-AD8MP.exe` in this repo is the ready-to-run Windows program (64-bit, no install). Put it in a folder you can write to (e.g. `D:\Programs\AD8MP\HFProp`); `land110m.json` beside it gives the world map coastlines offline. Windows SmartScreen may warn because it is not code-signed: choose "More info" → "Run anyway".

## Build
Requires Go 1.24+. The user interface (`web/index.html`) and icon are embedded in the executable; `rsrc_windows_amd64.syso` carries the Windows icon resource (rebuild it from `icon/` with `llvm-rc` + `llvm-cvtres` if you change the icon).

```
go build -ldflags "-H windowsgui -s -w" -o HFPropagation-AD8MP.exe .
```

Run `HFPropagation-AD8MP.exe`; it opens in an Edge/Chrome app window (or your default browser). See `README.txt` for full usage notes.

## About
This program is theoretical, just as antenna modeling software is theoretical. Your mileage on any transmission may vary. The program was born out of a desire to better understand what was happening when the electrons left my antenna. All I can say is try entering data as best you can, and see if there is any truth in what you see. Being that I really didn't write the program, but only prompted Claude AI with what I was looking for with a few very minor tweaks, I do not make any claims of accuracy, or take claim to any copyright. This is purely open source, and free to the world (you get what you pay for). My personal experimenting so far shows that this is a reasonable approximation of what is happening in the ionosphere when the electrons leave the radiator. I hope you enjoy learning as much as I do. God Bless and 73, AD8MP.
