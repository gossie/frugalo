import AccountPanel from "./AccountPanel";
import type { Account } from "./model"

interface AccountListProps {
    accounts: Account[];
    onAccountDeletion: () => void
}

function AccountList(props: AccountListProps) {
    return (
        <div id="account-list">
            {props.accounts.map(a => 
                <AccountPanel key={a.id} account={a} onAccountDeletion={props.onAccountDeletion} />
            )}
        </div>
    )
}

export default AccountList