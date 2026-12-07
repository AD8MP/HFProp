# HF Propagation - AD8MP — HF Ionospheric Ray Tracer

A stand-alone Windows program that shows what happens to a radio wave leaving an amateur radio station: how it refracts and reflects in the D, E, F1 and F2 layers, hops off the ground, gets absorbed, ducts between layers, goes once around the world, or escapes into space.

By David M Peterson, AD8MP.

## Features
- 2-D Haselgrove ray tracing (RK4) through a Chapman-layer ionosphere that varies along the great-circle path with the real sun position: day, grey line and night.
- foF2 from a sun-position + solar-flux model, from your own foF2 / MUF(3000)F2 values, or from live ionosondes (prop.kc2g.com / GIRO) with solar flux and Kp from NOAA SWPC.
- Fan of take-off angles, single ray, or every band from 160 m to 6 m; dipole-height lobe angle; best take-off angle to a target grid.
- Signal strength at each landing (dBm, S-units, SNR) from power, antenna gains, path spreading, absorption, ground losses and ITU-R P.372 noise.
- Globe cross-section (rotatable by dragging the rim) and unrolled distance × height views, world map with terminator and landing points, sporadic-E cloud, MUF/LUF tracing.

## Download
`HFPropagation-AD8MP.exe` in this repo is the ready-to-run Windows program (64-bit, no install). Windows SmartScreen may warn because it is not code-signed: choose "More info" → "Run anyway".

## Build
Requires Go 1.24+. The user interface (`web/index.html`) is embedded in the executable.

```
go build -ldflags "-H windowsgui -s -w" -o HFPropagation-AD8MP.exe .
```

Run `HFPropagation-AD8MP.exe`; it opens in an Edge/Chrome app window (or your default browser). See `README.txt` for full usage notes.
