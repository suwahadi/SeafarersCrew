import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { Contract } from '@/api/contracts'
import { mockApi, renderApp } from '@/test/utils'
import { DeleteContractDialog, deleteConsequences } from './DeleteContractDialog'

const crew = { id: 'ABC123XYZ', name: 'Budi Santoso' }
const contract = (status: Contract['status']) => ({ id: 'CT4K9P2XW', status, crew })

describe('deleteConsequences', () => {
  it('warns that an Active contract takes the crew member off board and removes its reliefs', () => {
    expect(deleteConsequences(contract('active'))[0]).toMatch(/no longer On Board.*Available.*relief plans/)
  })

  it('warns that a finished contract takes its sea service record with it', () => {
    for (const status of ['completed', 'terminated'] as const) {
      expect(deleteConsequences(contract(status))[0]).toMatch(/sea service record .* removed from Budi Santoso/)
    }
  })

  it('only mentions the allowances for a draft', () => {
    expect(deleteConsequences(contract('draft'))).toHaveLength(1)
  })
})

describe('DeleteContractDialog', () => {
  it('deletes the contract on confirm and reports it', async () => {
    const calls = mockApi((c) => (c.method === 'DELETE' ? { body: { data: null } } : undefined))
    const onClose = vi.fn()
    const onDeleted = vi.fn()
    const user = userEvent.setup()
    renderApp(<DeleteContractDialog contract={contract('active')} onClose={onClose} onDeleted={onDeleted} />)

    expect(screen.getByText(/no longer On Board/)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Delete contract' }))

    await waitFor(() => expect(onDeleted).toHaveBeenCalled())
    expect(calls).toContainEqual(expect.objectContaining({ method: 'DELETE', path: '/contracts/CT4K9P2XW' }))
    expect(onClose).toHaveBeenCalled()
    expect(await screen.findByText('Contract CT4K9P2XW deleted.')).toBeInTheDocument()
  })

  it('keeps the dialog open and shows the server error when deleting fails', async () => {
    mockApi(() => ({ status: 404, body: { error: { code: 'not_found', message: 'Contract not found.' } } }))
    const onClose = vi.fn()
    const user = userEvent.setup()
    renderApp(<DeleteContractDialog contract={contract('draft')} onClose={onClose} />)

    await user.click(screen.getByRole('button', { name: 'Delete contract' }))

    expect(await screen.findByText('Contract not found.')).toBeInTheDocument()
    expect(onClose).not.toHaveBeenCalled()
  })
})
