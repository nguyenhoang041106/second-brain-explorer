---
tags: [project, electronics]
status: active
updated: 2026-12-20
---
# Weather station

A sensor box on the balcony that logs temperature, humidity and rain every 10 minutes.

## Current status

- 2026-12-20: the battery lasted 19 days. Target was 14.
- Next: a better rain cover.

## Parts

1. Temperature and humidity sensor
2. Tipping-bucket rain gauge
3. Battery pack with a small solar panel

## Reading the sensor

```python
def average(samples):
    # drop the highest and lowest reading
    kept = sorted(samples)[1:-1]
    return sum(kept) / len(kept)
```

The averaging idea comes from [[Noise filtering]], which is not written yet. See also [[Rooftop garden]].
