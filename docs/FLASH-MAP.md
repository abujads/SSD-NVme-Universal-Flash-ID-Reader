# Channel / CE map (v1.1.0)

After Read Flash ID, click CH / CE Map. The report displays channels in groups of four, CE rows, and every parsed hex byte. Use horizontal and vertical scrollbars as needed. Full Report returns to the original report. Flash-map.txt is saved with the current target and engine in the session directory.

- Direct: an original utility explicitly supplied a `Ch0CE0:` style hexadecimal response.
- `~`: inferred from consistent global CH and CE bitmasks and a complete set of contiguous, identical plausible bank IDs. Not a direct read of individual coordinates or proof of physical wiring.
- `[zero]` and `[FF]`: an explicitly reported all-zero/all-FF response, not proof of absence or failure.
- `?`: no response at that coordinate in this report; not a failed NAND diagnosis.
- `!`: invalid or conflicting responses. A target mismatch discards the map. Failed processes or unconfirmed report targets are labeled candidates.
- If only bank numbers are available, or bank data is mixed/incomplete, the original bank list is retained without assuming bank ordering.

Map dimensions expand with reported coordinates up to CH31/CE31. The minimum four-channel/four-CE display is not a claim about actual hardware geometry. The map does not send new commands, alter firmware, or count physical chips. Existing backend warnings still apply.
