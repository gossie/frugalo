import type { Account } from "../api/accounts"
import { deleteAccount } from "../requests"
import SavingForm from "./SavingForm"
import { currency } from "../utils"

interface AccountProps {
    account: Account
    yearsOverruled: number
    onAccountUpdate: () => void
    onAccountDeletion: () => void
}

function AccountPanel(props: AccountProps) {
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
                <SavingForm account={props.account} yearsOverruled={props.yearsOverruled} onUpdateAccount={props.onAccountUpdate} />
                <b>Balance:</b> {currency(props.account.balance)}
            </div>
            <div className="footer"></div>
        </div>
    )
}

export default AccountPanel