import type { Account } from "./model"
import { deleteAccount } from "./requests";

interface AccountListProps {
    accounts: Account[];
    onAccountDeletion: () => void
}

function AccountList(props: AccountListProps) {
    const remove = (accountId: number) => {
        deleteAccount(accountId)
            .then(props.onAccountDeletion)
    }

    const accounts = props.accounts.map(a => 
        <div key={a.id} className="account">
            <div className="head">{a.name}</div>
            <div className="body"><b>Balance:</b> {a.balance}</div>
            <div className="footer"><button onClick={() => remove(a.id)}>Löschen</button></div>
        </div>
    )

    return (
        <div id="account-list">
            {accounts}
        </div>
    )
}

export default AccountList