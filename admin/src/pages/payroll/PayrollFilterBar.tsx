import type { PayrollFacets } from '@/api/payroll'
import { MultiSelect } from '@/components/forms/MultiSelect'
import { Button } from '@/components/ui/Button'
import { EMPTY_FILTERS, activeFilterCount, type PayrollFilters } from './filters'

interface Props {
  value: PayrollFilters
  facets: PayrollFacets
  onChange: (filters: PayrollFilters) => void
}

const options = (values: string[]) => values.map((v) => ({ value: v, label: v }))

const toggleClass =
  'flex h-9 cursor-pointer items-center gap-2 rounded-md bg-white px-3 text-sm whitespace-nowrap text-slate-700 ring-1 ring-inset ring-slate-300 has-checked:bg-navy-50 has-checked:text-navy-800 has-checked:ring-navy-400 max-sm:h-10'

export function PayrollFilterBar({ value, facets, onChange }: Props) {
  const set = <K extends keyof PayrollFilters>(key: K, v: PayrollFilters[K]) => onChange({ ...value, [key]: v })

  return (
    <div className="filter-bar mb-3" role="group" aria-label="Payroll filters">
      <MultiSelect label="Bank" hideLabel placeholder="All banks" options={options(facets.banks)} value={value.bank} onChange={(v) => set('bank', v)} />
      <MultiSelect label="Vessel" hideLabel placeholder="All vessels" options={options(facets.vessels)} value={value.vessel} onChange={(v) => set('vessel', v)} />
      <MultiSelect label="Rank" hideLabel placeholder="All ranks" options={options(facets.ranks)} value={value.rank} onChange={(v) => set('rank', v)} />
      <label className={toggleClass}>
        <input type="checkbox" checked={value.has_remark} onChange={(e) => set('has_remark', e.target.checked)} className="h-4 w-4 rounded border-slate-300" />
        With a remark
      </label>
      <label className={toggleClass}>
        <input type="checkbox" checked={value.no_usd} onChange={(e) => set('no_usd', e.target.checked)} className="h-4 w-4 rounded border-slate-300" />
        Without USD
      </label>
      {activeFilterCount(value) > 0 ? (
        <Button variant="ghost" size="sm" onClick={() => onChange(EMPTY_FILTERS)}>
          Clear filters
        </Button>
      ) : null}
    </div>
  )
}
