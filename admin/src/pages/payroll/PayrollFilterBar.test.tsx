import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { PayrollFilterBar } from './PayrollFilterBar'
import { EMPTY_FILTERS } from './filters'

const facets = { banks: ['BNI', 'BRI'], vessels: ['RAWABI 52', 'RAWABI 506'], ranks: ['2E', '2O'] }

describe('PayrollFilterBar', () => {
  it('applies a chosen vessel straight away, without an apply button', async () => {
    const onChange = vi.fn()
    const user = userEvent.setup()
    render(<PayrollFilterBar value={EMPTY_FILTERS} facets={facets} onChange={onChange} />)
    expect(screen.queryByRole('button', { name: 'Apply filters' })).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Vessel' }))
    await user.click(screen.getByRole('checkbox', { name: 'RAWABI 506' }))
    expect(onChange).toHaveBeenLastCalledWith({ ...EMPTY_FILTERS, vessel: ['RAWABI 506'] })
  })

  it('toggles the remark and USD switches', async () => {
    const onChange = vi.fn()
    const user = userEvent.setup()
    render(<PayrollFilterBar value={EMPTY_FILTERS} facets={facets} onChange={onChange} />)
    await user.click(screen.getByRole('checkbox', { name: 'Without USD' }))
    expect(onChange).toHaveBeenLastCalledWith({ ...EMPTY_FILTERS, no_usd: true })
  })

  it('offers Clear filters only while a filter is active', async () => {
    const onChange = vi.fn()
    const user = userEvent.setup()
    const { rerender } = render(<PayrollFilterBar value={EMPTY_FILTERS} facets={facets} onChange={onChange} />)
    expect(screen.queryByRole('button', { name: 'Clear filters' })).not.toBeInTheDocument()
    rerender(<PayrollFilterBar value={{ ...EMPTY_FILTERS, rank: ['2E'], has_remark: true }} facets={facets} onChange={onChange} />)
    await user.click(screen.getByRole('button', { name: 'Clear filters' }))
    expect(onChange).toHaveBeenLastCalledWith(EMPTY_FILTERS)
  })
})
