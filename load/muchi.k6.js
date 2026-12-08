// Prueba de carga de MUCHI con k6.
//
// Golpea el BFF real (FastAPI) con la API falsa de las pruebas E2E detrás
// (frontend/e2e/fake_bff.py). Mide lo que agrega el BFF —validación, presenter,
// JSON— sin depender de tiendas reales ni de la red, así los números son
// estables entre corridas.
//
//   k6 run load/muchi.k6.js
//   BASE_URL=https://otro-bff.test k6 run load/muchi.k6.js
//
// Cada usuario virtual hace el recorrido de una persona: abre el sitio (config,
// juegos y frases de Muchi), busca una lista y consulta los resultados.
import http from 'k6/http'
import { check, group, sleep } from 'k6'

const BASE_URL = __ENV.BASE_URL || 'http://127.0.0.1:8000'

export const options = {
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
  scenarios: {
    // Rampa incremental: sube, se sostiene y baja, para ver si la latencia
    // crece con la carga o se mantiene plana.
    rampa: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '15s', target: 10 },
        { duration: '15s', target: 25 },
        { duration: '20s', target: 25 },
        { duration: '10s', target: 0 },
      ],
      gracefulRampDown: '5s',
    },
  },
  // Los umbrales son el SLA: si uno se rompe, k6 termina con error y el CI falla.
  thresholds: {
    http_req_failed: ['rate<0.01'],
    checks: ['rate>0.99'],
    'http_req_duration{endpoint:config}': ['p(95)<300'],
    'http_req_duration{endpoint:games}': ['p(95)<300'],
    'http_req_duration{endpoint:create_search}': ['p(95)<500'],
    'http_req_duration{endpoint:read_search}': ['p(95)<500'],
    http_req_duration: ['p(95)<500', 'p(99)<1000'],
  },
}

const json = { headers: { 'Content-Type': 'application/json', 'Accept-Language': 'es' } }

export default function () {
  group('abrir el sitio', () => {
    const config = http.get(`${BASE_URL}/api/config`, { tags: { endpoint: 'config' } })
    check(config, {
      'config responde 200': (r) => r.status === 200,
      'config trae los límites': (r) => r.json('limits.max_cards') === 100,
    })
    const games = http.get(`${BASE_URL}/api/supported-games`, { tags: { endpoint: 'games' } })
    check(games, {
      'juegos responde 200': (r) => r.status === 200,
      'juegos no viene vacío': (r) => (r.json('games') || []).length > 0,
    })
  })

  sleep(1)

  group('buscar una lista', () => {
    const key = `k6-${__VU}-${__ITER}-${Date.now()}`
    const created = http.post(`${BASE_URL}/api/searches`, JSON.stringify({
      text: 'Agumon\nCarta Inexistente', game: 'digimon', key, match: 'exact', kind: 'single',
    }), { ...json, tags: { endpoint: 'create_search' } })
    const ok = check(created, {
      'crear búsqueda responde 200': (r) => r.status === 200,
      'la búsqueda tiene id': (r) => !!r.json('state.id'),
    })
    if (!ok) return

    const id = created.json('state.id')
    const results = http.get(`${BASE_URL}/api/searches/${id}?after=0&match=exact`,
      { tags: { endpoint: 'read_search' } })
    check(results, {
      'resultados responde 200': (r) => r.status === 200,
      'la búsqueda terminó': (r) => r.json('state.done') === true,
      'marca una sola oferta como la más barata': (r) =>
        (r.json('offers') || []).filter((o) => o.best).length === 1,
    })
  })

  sleep(1)
}

// --- Reportes: texto en la consola, JSON completo y JUnit XML para el CI ---

const ms = (v) => (v === undefined ? '—' : `${v.toFixed(0)} ms`)
const xml = (s) => String(s).replace(/[<>&"']/g,
  (c) => ({ '<': '&lt;', '>': '&gt;', '&': '&amp;', '"': '&quot;', "'": '&apos;' }[c]))

function thresholdResults(data) {
  const rows = []
  for (const [metric, body] of Object.entries(data.metrics)) {
    for (const [rule, result] of Object.entries(body.thresholds || {})) {
      rows.push({ metric, rule, ok: result.ok })
    }
  }
  return rows
}

function junit(data) {
  const rows = thresholdResults(data)
  const failures = rows.filter((r) => !r.ok).length
  const cases = rows.map((r) => `    <testcase classname="k6.umbrales" name="${xml(`${r.metric} ${r.rule}`)}">${
    r.ok ? '' : `<failure message="${xml(`Se rompió ${r.metric} ${r.rule}`)}"/>`}</testcase>`)
  return `<?xml version="1.0" encoding="UTF-8"?>
<testsuites tests="${rows.length}" failures="${failures}">
  <testsuite name="Carga MUCHI (k6)" tests="${rows.length}" failures="${failures}">
${cases.join('\n')}
  </testsuite>
</testsuites>
`
}

function text(data) {
  const m = data.metrics
  const lines = ['', 'Carga MUCHI (k6)', '']
  const reqs = m.http_reqs?.values
  lines.push(`Peticiones: ${reqs?.count ?? 0} (${(reqs?.rate ?? 0).toFixed(1)} por segundo)`)
  lines.push(`Errores: ${((m.http_req_failed?.values.rate ?? 0) * 100).toFixed(2)} %`)
  lines.push(`Usuarios virtuales: hasta ${m.vus_max?.values.max ?? 0}`)
  lines.push('')
  lines.push('Latencia por endpoint:       p(95)      p(99)      máx')
  for (const name of ['config', 'games', 'create_search', 'read_search']) {
    const v = m[`http_req_duration{endpoint:${name}}`]?.values || {}
    lines.push(`  ${name.padEnd(24)} ${ms(v['p(95)']).padStart(8)}   ${ms(v['p(99)']).padStart(8)}   ${ms(v.max).padStart(8)}`)
  }
  lines.push('')
  for (const r of thresholdResults(data)) lines.push(`${r.ok ? '✓' : '✗'} ${r.metric} ${r.rule}`)
  lines.push('')
  return lines.join('\n')
}

export function handleSummary(data) {
  const dir = __ENV.REPORT_DIR || 'reports'
  return {
    stdout: text(data),
    [`${dir}/junit-k6.xml`]: junit(data),
    [`${dir}/k6-summary.json`]: JSON.stringify(data, null, 2),
  }
}
