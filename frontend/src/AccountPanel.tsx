import type { Account } from "./api/accounts"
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
            <div className="head">
                <div>{props.account.name}</div>
                <div><button onClick={() => remove(props.account.id)}>X</button></div>
            </div>
            <div className="body">
                <SavingForm account={props.account} onUpdateAccount={props.onAccountUpdate} />
                <b>Balance:</b> {currency(props.account.balance)}
            </div>
            <div className="footer"></div>
        </div>
    )
}

export default AccountPanel