import AccountPanel from "./AccountPanel";
import type { Account } from "../api/accounts";

interface AccountListProps {
    accounts: Account[];
    onAccountUpdate: () => void
    onAccountDeletion: () => void
}

function AccountList(props: AccountListProps) {
    return (
        <div id="account-list">
            {props.accounts.map(a => 
                <AccountPanel key={a.id} account={a} onAccountUpdate={props.onAccountUpdate} onAccountDeletion={props.onAccountDeletion} />
            )}
        </div>
    )
}

export default AccountList