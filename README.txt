HF PROPAGATION - AD8MP  -  HF Ionospheric Ray Tracer
===================================================
Created for David M Peterson, AD8MP.

RUNNING IT
  Double-click HFPropagation-AD8MP.exe. It opens in its own window (Microsoft Edge "app" window,
  or Chrome, or your default browser if neither is found). Close the window to quit.
  Nothing to install. The first time, Windows SmartScreen may say "Windows protected your PC"
  because the program is not code-signed: click "More info" -> "Run anyway".

WHAT IT SHOWS
  A radio wave leaving your station is traced step by step (Haselgrove ray equations, RK4)
  through a D / E / F1 / F2 ionosphere that changes along the great-circle path with the real
  sun position. You see it refract, reflect, skip, hop off the ground, get absorbed, duct
  around the globe (stopping after one full trip around the Earth) or escape into space.

  Globe view    - cross-section of the Earth along your beam heading (heights exaggerated).
  Unrolled view - distance along the path vs. height, good for counting hops.
  World map     - your great-circle path, where each hop lands, the day/night terminator
                  and grey line, and the subsolar point.
  Results       - for the selected ray: which layer reflected it at what height, where each
                  hop comes down (km/miles, grid square), absorption, plus a table of all rays.

CONTROLS
  Saved setups Type a name and press Save to store every setting (station, beam, target,
               frequency, angles, time, solar flux, Kp, foF2 source and values, sporadic E,
               signal-strength inputs and display options) as a file in the "settings"
               folder beside the program (for example settings\15m to Europe.json).
               Pick a name under Recall and press Load (or double-click) to bring it back;
               the trash button deletes it. The program always opens with the setup you
               saved last. Setups that use live ionosonde data refresh it on loading.
  Station      Grid square (or lat,lon), beam azimuth, and "Aim at" a grid to set the bearing.
               The Map button beside "Aim at" opens a zoomable world map with
               the Maidenhead grid: double-click a square to aim at it.
  Signal       Band / frequency, take-off angle, ray mode:
                 Fan    - a spread of take-off angles at one frequency
                 Single - one ray
                 Sweep  - every band from 160 m to 6 m at one angle
               "Use lobe" sets the angle from a horizontal dipole's height.
               "Find best take-off angle" searches for the angle that lands on your target.
  Signal       TX power (W), TX and RX antenna gain (dBi), other losses (feedline,
  strength     polarization, fading), mode (SSB / CW / FT8) and receive noise (city,
               residential, rural, quiet rural). Each hop then shows the received level in
               dBm and S-units (S9 = -73 dBm, 6 dB per S-unit) and the signal-to-noise ratio,
               rated solid copy / weak / below the noise.
               Received = power + gains - free-space spreading over the actual ray path
                          - ionospheric absorption - 2 dB per ground reflection - other loss.
               Noise = ITU-R P.372 man-made + galactic noise in the mode's bandwidth.
               Antenna gain is what you enter: the model does not apply an antenna pattern,
               so use the gain at the take-off angle you are studying.
  Time & sun   Any UTC date/time, a 24-hour slider and "Play", and one-click presets for
               midday, midnight, dawn grey line and dusk grey line at your station.
  Ionosphere   Solar flux (SFI) and Kp, and where foF2 comes from:
                 Model  - computed from the sun position and solar flux
                 Mine   - type in your own foF2 and MUF(3000)F2 (sets layer height)
                 Live   - downloads current ionosonde foF2 / MUF(3000) / hmF2
                          (prop.kc2g.com, GIRO network) plus solar flux and Kp (NOAA SWPC)
               Optional sporadic-E cloud (foEs and its distance along the path).
               Optional F2 effects, each switched on or off separately:
                 F2 winter anomaly (on by default) - daytime F2 denser in local winter,
                   weaker in summer, at mid-latitudes; stronger at high solar flux.
                 Post-sunset enhancement (off by default) - F layer lifted and foF2 held
                   up for a few hours after sunset; strong near the magnetic equator
                   (evening TEP), mild "typical" effect at mid-latitudes.
  "Trace MUF & LUF" finds the highest frequency that comes back at the selected angle and
  the lowest one with 20 dB or less first-hop absorption.

  Units        Display > Units switches every distance and height between metric (km)
               and imperial (miles); the choice is saved with your setups.

  Options      Press "Options" (the gear button) (or F2) to switch the on/off settings: sporadic E, F2 winter
               anomaly, post-sunset enhancement, animation, ionosphere shading and the sun
               marker. The sidebar lists which ones are on.

  Help         Press "? Help" (or F1) for: how every calculation is done, with sources;
               every field and term explained; how to use the program; ionospheric ducting; and About.

  Mouse: scroll = zoom, drag = pan, double-click = re-fit (also un-rotates),
         click a ray to select it.
         World map: double-click to swap it with the main view; double-click again
         (on the map or the small view) to swap back.
         Globe view: put the pointer on the rim of the globe (the cursor changes to <->)
         and drag left or right to rotate the globe.

NOTES
  This is a teaching / planning model, not a full IRI or VOACAP prediction: the Earth's
  magnetic field (o/x splitting) is ignored and the layer climatology is simplified.
  Internet is only needed for the live data and the world-map coastlines (cached in
  land110m.json beside the exe after the first download).

  The "source" folder holds the Go and HTML source. To rebuild:
     go build -ldflags "-H windowsgui -s -w" -o HFPropagation-AD8MP.exe .
