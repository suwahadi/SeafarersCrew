import { useMutation, useQueryClient } from '@tanstack/react-query'
import { errorMessage } from '@/api/client'
import { contractsApi, type Contract } from '@/api/contracts'
import { ConfirmDialog } from '@/components/ui/Modal'
import { useToast } from '@/components/ui/Toast'

interface Props {
  contract: Pick<Contract, 'id' | 'status' | 'crew'> | null
  onClose: () => void
  onDeleted?: () => void
}

export function deleteConsequences(contract: Pick<Contract, 'status' | 'crew'>): string[] {
  const crew = contract.crew.name
  const lines = ['Its allowances are removed with it. Generated documents and email logs stay in their history.']
  if (contract.status === 'active') {
    lines.unshift(`${crew} is no longer On Board: their status returns to Available, and the relief plans for this contract are removed.`)
  }
  if (contract.status === 'completed' || contract.status === 'terminated') {
    lines.unshift(`The sea service record created from this contract is removed from ${crew}'s experience and sea service totals.`)
  }
  return lines
}

export function DeleteContractDialog({ contract, onClose, onDeleted }: Props) {
  const qc = useQueryClient()
  const toast = useToast()
  const remove = useMutation({
    mutationFn: (id: string) => contractsApi.remove(id),
    onSuccess: (_, id) => {
      void qc.invalidateQueries({ queryKey: ['grid'] })
      void qc.invalidateQueries({ queryKey: ['crews'] })
      qc.removeQueries({ queryKey: ['contract', id] })
      toast.success(`Contract ${id} deleted.`)
      onClose()
      onDeleted?.()
    },
    onError: (err) => toast.error(errorMessage(err)),
  })

  return (
    <ConfirmDialog
      open={contract !== null}
      title="Delete contract"
      message={
        contract ? (
          <div className="space-y-2">
            <p>
              Delete contract <strong>{contract.id}</strong> of {contract.crew.name}? This cannot be undone.
            </p>
            <ul className="list-disc space-y-1 pl-5">
              {deleteConsequences(contract).map((line) => (
                <li key={line}>{line}</li>
              ))}
            </ul>
          </div>
        ) : null
      }
      confirmLabel="Delete contract"
      danger
      loading={remove.isPending}
      onConfirm={() => {
        if (contract) remove.mutate(contract.id)
      }}
      onClose={onClose}
    />
  )
}
