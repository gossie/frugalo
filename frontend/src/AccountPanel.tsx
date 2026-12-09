import { useState } from "react"
import type { Account, SavingPlan } from "./model"
import { deleteAccount } from "./requests"
import SavingForm from "./SavingForm"
import SavingPlanTable from "./SavingPlanTable"

interface AccountProps {
    account: Account
    onAccountDeletion: () => void
}

function AccountPanel(props: AccountProps) {
    const [account, setAccount] = useState(props.account)
    const [savingPlan, setSavingPlan] = useState<SavingPlan>()
    const [savingPlanOpen, setSavingPlanOpen] = useState(false)

    const remove = (accountId: number) => {
        deleteAccount(accountId)
            .then(props.onAccountDeletion)
    }

    return (
        <div key={account.id} className="account">
            <div className="head">{account.name}</div>
            <div className="body">
                <SavingForm account={account} onUpdateAccount={setAccount} onCalculate={setSavingPlan} />
                <b>Balance:</b> {Math.round(account.balance * 100) / 100} €
            </div>
            { savingPlan && 
                <div>
                    <div>
                        <a onClick={() => setSavingPlanOpen(o => !o)} href="#">Tabelle</a>
                    </div>
                    { savingPlanOpen && <SavingPlanTable savingPlan={savingPlan} /> }
                </div>
            }
            <div className="footer"><button onClick={() => remove(account.id)}>Löschen</button></div>
        </div>
    )
}

export default AccountPanel