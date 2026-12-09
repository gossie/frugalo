import type { Account } from "./model"
import { deleteAccount } from "./requests"
import SavingForm from "./SavingForm"
import { currency } from "./utils"

interface AccountProps {
    account: Account
    onAccountUpdate: () => void
    onAccountDeletion: () => void
}

function AccountPanel(props: AccountProps) {
    // const [account, setAccount] = useState(props.account)
    // const [savingPlan, setSavingPlan] = useState<SavingPlan>()
    // const [savingPlanOpen, setSavingPlanOpen] = useState(false)

    const remove = (accountId: number) => {
        deleteAccount(accountId)
            .then(props.onAccountDeletion)
    }

    return (
        <div key={props.account.id} className="account">
            <div className="head">{props.account.name}</div>
            <div className="body">
                <SavingForm account={props.account} onUpdateAccount={props.onAccountUpdate} />
                <b>Balance:</b> {currency(props.account.balance)}
            </div>
            {/* { savingPlan && 
                <div>
                    <div>
                        <a onClick={() => setSavingPlanOpen(o => !o)} href="#">Tabelle</a>
                    </div>
                    { savingPlanOpen && <SavingPlanTable savingPlan={savingPlan} /> }
                </div>
            } */}
            <div className="footer"><button onClick={() => remove(props.account.id)}>Löschen</button></div>
        </div>
    )
}

export default AccountPanel