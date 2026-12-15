<script setup lang="ts">
import { toast } from 'vue-sonner'
import { useQueryClient } from '@tanstack/vue-query'
import { tradesKey } from '~/types'

definePageMeta({ middleware: 'auth', layout: 'dashboard' })

type ImportRow = {
  line: number
  pair: string
  direction: 'long' | 'short'
  openedAt: string
  closedAt?: string
  entry?: number
  stopLoss?: number
  takeProfit?: number
  exitPrice?: number
  lotSize?: number
  commission: number
  swap: number
  notes?: string
  status: 'open' | 'closed'
  error?: string
  imported?: boolean
}

const api = useApi()
const queryClient = useQueryClient()
const { data: accounts } = useAccounts()
const accountId = ref('')
const rows = ref<ImportRow[]>([])
const fileName = ref('')
const importing = ref(false)
const progress = ref(0)
const importTotal = ref(0)
const summary = ref('')
const panel = 'rounded-2xl border border-border bg-surface p-4 md:p-5'
const input =
  'h-11 w-full rounded-xl border border-border bg-bg px-3.5 text-sm outline-none focus:border-primary focus-visible:ring-2 focus-visible:ring-primary/30'

const validRows = computed(() => rows.value.filter((row) => !row.error && !row.imported))
const invalidRows = computed(() => rows.value.filter((row) => row.error))

function parseCsv(text: string): string[][] {
  const result: string[][] = []
  let row: string[] = []
  let cell = ''
  let quoted = false
  for (let i = 0; i < text.length; i++) {
    const char = text[i]!
    if (quoted) {
      if (char === '"' && text[i + 1] === '"') {
        cell += '"'
        i++
      } else if (char === '"') quoted = false
      else cell += char
    } else if (char === '"') quoted = true
    else if (char === ',') {
      row.push(cell.trim())
      cell = ''
    } else if (char === '\n' || char === '\r') {
      if (char === '\r' && text[i + 1] === '\n') i++
      row.push(cell.trim())
      if (row.some((value) => value !== '')) result.push(row)
      row = []
      cell = ''
    } else cell += char
  }
  if (quoted) throw new Error('The CSV has an unfinished quoted field.')
  row.push(cell.trim())
  if (row.some((value) => value !== '')) result.push(row)
  return result
}

function parseOptionalNumber(value: string | undefined): number | undefined {
  if (!value?.trim()) return undefined
  const number = Number(value.replaceAll(',', ''))
  if (!Number.isFinite(number)) throw new Error(`“${value}” is not a number.`)
  return number
}

function parseDate(value: string | undefined): string | undefined {
  if (!value?.trim()) return undefined
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) throw new Error(`“${value}” is not a recognizable date.`)
  return date.toISOString()
}

function findColumn(header: string[], ...names: string[]): number {
  const normalized = header.map((value) => value.toLowerCase().replace(/[ _-]/g, ''))
  return normalized.findIndex((value) => names.includes(value))
}

function cellAt(record: string[], header: string[], ...names: string[]): string {
  const index = findColumn(header, ...names)
  return index < 0 ? '' : (record[index] ?? '')
}

function buildRows(records: string[][]): ImportRow[] {
  if (records.length > 501) throw new Error('A CSV can contain at most 500 trades per import.')
  const [header = [], ...data] = records
  const pairIndex = findColumn(header, 'pair', 'symbol', 'instrument')
  const directionIndex = findColumn(header, 'direction', 'side', 'type')
  const openIndex = findColumn(header, 'openedat', 'opentime', 'opendate', 'date')
  if (pairIndex < 0 || directionIndex < 0 || openIndex < 0) {
    throw new Error(
      'CSV needs Pair, Direction, and Opened At columns. See the sample format below.',
    )
  }

  return data.map((record, index) => {
    const line = index + 2
    try {
      const pair = (record[pairIndex] ?? '').trim().toUpperCase().replaceAll(' ', '')
      const side = (record[directionIndex] ?? '').trim().toLowerCase()
      const direction = ['buy', 'long'].includes(side)
        ? 'long'
        : ['sell', 'short'].includes(side)
          ? 'short'
          : null
      if (!pair) throw new Error('Pair is required.')
      if (!direction) throw new Error('Direction must be Buy/Long or Sell/Short.')
      const openedAt = parseDate(record[openIndex])
      if (!openedAt) throw new Error('Opened At is required.')
      const closedAt = parseDate(cellAt(record, header, 'closedat', 'closetime', 'closedate'))
      const exitPrice = parseOptionalNumber(cellAt(record, header, 'exitprice', 'closeprice'))
      const status = closedAt || exitPrice !== undefined ? 'closed' : 'open'
      if (status === 'closed' && exitPrice === undefined)
        throw new Error('Closed trades need an Exit Price.')
      return {
        line,
        pair,
        direction,
        openedAt,
        closedAt,
        entry: parseOptionalNumber(cellAt(record, header, 'entry', 'entryprice')),
        stopLoss: parseOptionalNumber(cellAt(record, header, 'stoploss', 'sl')),
        takeProfit: parseOptionalNumber(cellAt(record, header, 'takeprofit', 'tp')),
        exitPrice,
        lotSize: parseOptionalNumber(cellAt(record, header, 'lotsize', 'lots', 'volume')),
        commission: parseOptionalNumber(cellAt(record, header, 'commission', 'fees')) ?? 0,
        swap: parseOptionalNumber(cellAt(record, header, 'swap')) ?? 0,
        notes: cellAt(record, header, 'notes', 'comment') || undefined,
        status,
      }
    } catch (error) {
      return {
        line,
        pair: record[pairIndex] ?? '',
        direction: 'long' as const,
        openedAt: '',
        commission: 0,
        swap: 0,
        status: 'open' as const,
        error: error instanceof Error ? error.message : 'Invalid row.',
      }
    }
  })
}

async function onFile(event: Event): Promise<void> {
  const inputEl = event.target as HTMLInputElement
  const file = inputEl.files?.[0]
  inputEl.value = ''
  if (!file) return
  if (file.size > 2 * 1024 * 1024) {
    toast.error('CSV file must be 2 MB or smaller.')
    return
  }
  try {
    rows.value = buildRows(parseCsv((await file.text()).replace(/^\uFEFF/, '')))
    fileName.value = file.name
    summary.value = ''
  } catch (error) {
    rows.value = []
    toast.error(error instanceof Error ? error.message : 'Could not read this CSV.')
  }
}

async function importTrades(): Promise<void> {
  if (importing.value || !accountId.value || validRows.value.length === 0) return
  importing.value = true
  progress.value = 0
  importTotal.value = validRows.value.length
  let imported = 0
  const failures: string[] = []
  const failedLines = new Set<number>()
  for (const row of validRows.value) {
    try {
      await api.post('/trades/', {
        account_id: accountId.value,
        pair: row.pair,
        direction: row.direction,
        opened_at: row.openedAt,
        closed_at: row.closedAt,
        entry: row.entry,
        stop_loss: row.stopLoss,
        take_profit: row.takeProfit,
        exit_price: row.exitPrice,
        lot_size: row.lotSize,
        commission: row.commission,
        swap: row.swap,
        notes: row.notes,
        status: row.status,
      })
      imported++
    } catch {
      failures.push(`Row ${row.line}`)
      failedLines.add(row.line)
    }
    progress.value++
  }
  rows.value = rows.value.map((row) =>
    failedLines.has(row.line)
      ? { ...row, error: 'Import failed. Correct the row or retry.' }
      : { ...row, imported: true },
  )
  await queryClient.invalidateQueries({ queryKey: tradesKey() })
  summary.value = failures.length
    ? `Imported ${imported}; failed: ${failures.join(', ')}. Failed rows remain safe to correct and try again.`
    : `Imported ${imported} ${imported === 1 ? 'trade' : 'trades'} successfully.`
  if (failures.length) toast.warning('Some rows could not be imported.')
  else toast.success(summary.value)
  importing.value = false
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between gap-3">
      <div>
        <NuxtLink to="/dashboard/trades" class="text-sm font-medium text-primary hover:underline"
          >← Trades</NuxtLink
        >
        <h1 class="mt-2 text-xl font-bold tracking-tight">Import trades</h1>
      </div>
    </div>

    <section :class="panel">
      <h2 class="text-base font-semibold">1. Choose an account</h2>
      <label class="mt-3 block max-w-md">
        <span class="sr-only">Account</span>
        <select v-model="accountId" :class="input" :disabled="importing">
          <option value="">Select account</option>
          <option v-for="account in accounts ?? []" :key="account.ID" :value="account.ID">
            {{ account.Name }} ({{ account.Currency }})
          </option>
        </select>
      </label>
    </section>

    <section :class="panel">
      <h2 class="text-base font-semibold">2. Upload and preview</h2>
      <p class="mt-1 text-sm text-muted">
        CSV only, up to 2 MB. Required columns: Pair, Direction, Opened At.
      </p>
      <label
        class="mt-4 flex min-h-24 cursor-pointer items-center justify-center rounded-xl border border-dashed border-border bg-bg px-4 text-center text-sm font-medium hover:border-primary"
      >
        <input
          type="file"
          accept=".csv,text/csv"
          class="sr-only"
          :disabled="importing"
          @change="onFile"
        />
        {{ fileName || 'Choose a CSV file' }}
      </label>
      <details class="mt-3 text-sm text-muted">
        <summary class="cursor-pointer font-medium text-text">Sample CSV columns</summary>
        <pre class="mt-2 overflow-x-auto rounded-lg bg-bg p-3 text-xs">
Pair,Direction,Opened At,Closed At,Entry,Stop Loss,Take Profit,Exit Price,Lot Size,Commission,Swap,Notes
EUR/USD,Buy,2026-01-10T09:30:00Z,2026-01-10T10:15:00Z,1.165,1.16,1.17,1.168,0.1,2,0,London setup</pre>
      </details>
    </section>

    <section v-if="rows.length" :class="panel">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-base font-semibold">Preview</h2>
        <p class="text-sm text-muted">
          {{ validRows.length }} ready · {{ invalidRows.length }} with errors
        </p>
      </div>
      <div class="mt-3 overflow-x-auto">
        <table class="w-full min-w-[600px] text-left text-sm">
          <thead class="text-xs uppercase text-muted">
            <tr>
              <th class="py-2 pr-3">Row</th>
              <th class="py-2 pr-3">Pair</th>
              <th class="py-2 pr-3">Direction</th>
              <th class="py-2 pr-3">Opened</th>
              <th class="py-2">Status</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in rows.slice(0, 100)" :key="row.line" class="border-t border-border">
              <td class="py-2 pr-3">{{ row.line }}</td>
              <td class="py-2 pr-3">{{ row.pair }}</td>
              <td class="py-2 pr-3">{{ row.direction }}</td>
              <td class="py-2 pr-3">
                {{ row.openedAt ? new Date(row.openedAt).toLocaleString() : '—' }}
              </td>
              <td class="py-2" :class="row.error ? 'text-danger' : 'text-success'">
                {{ row.error || (row.imported ? 'Imported' : 'Ready') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-if="rows.length > 100" class="mt-2 text-sm text-muted">
        Showing the first 100 rows. All valid rows will be imported.
      </p>
      <p v-if="summary" role="status" class="mt-3 text-sm">{{ summary }}</p>
      <div v-if="importing" class="mt-3" role="status" aria-live="polite">
        <p class="text-sm text-muted">Importing {{ progress }} of {{ importTotal }}…</p>
        <progress class="mt-2 w-full accent-primary" :value="progress" :max="importTotal" />
      </div>
      <button
        type="button"
        class="mt-4 inline-flex h-11 items-center rounded-xl bg-primary px-5 text-sm font-semibold text-on-primary hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-50"
        :disabled="!accountId || !validRows.length || importing"
        @click="importTrades"
      >
        {{ importing ? 'Importing…' : `Import ${validRows.length} trades` }}
      </button>
    </section>
  </div>
</template>
