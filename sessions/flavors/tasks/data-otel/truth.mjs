// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/telemetry-data', 'utf8'))
const point = data.resourceMetrics[0].scopeMetrics[0].metrics.find((m) => m.exponentialHistogram).exponentialHistogram.dataPoints[0]
console.log('The mean is ' + point.sum / Number(point.count))
