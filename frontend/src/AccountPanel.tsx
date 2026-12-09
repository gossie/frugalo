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
    const [savingPlan, setSavingPlan] = useState<SavingPlan>()
    const [savingPlanOpen, setSavingPlanOpen] = useState(false)

    const remove = (accountId: number) => {
        deleteAccount(accountId)
            .then(props.onAccountDeletion)
    }

    return (
        <div key={props.account.id} className="account">
            <div className="head">{props.account.name}</div>
            <div className="body">
                <SavingForm account={props.account} onCalculate={setSavingPlan} />
                <b>Balance:</b> {props.account.balance}
            </div>
            { savingPlan && 
                <div>
                    <div>
                        <a onClick={() => setSavingPlanOpen(o => !o)} href="#">Tabelle</a>
                    </div>
                    { savingPlanOpen && <SavingPlanTable savingPlan={savingPlan} /> }
                </div>
            }
            <div className="footer"><button onClick={() => remove(props.account.id)}>Löschen</button></div>
        </div>
    )
}

export default AccountPanel