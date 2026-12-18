import AccountPanel from "./AccountPanel";
import type { Account } from "../api/accounts";
import LabeledInput from "../controls/LabeledInput";
import { useEffect, useState } from "react";

interface AccountListProps {
    accounts: Account[];
    onAccountUpdate: () => void
    onAccountDeletion: () => void
}

function AccountList(props: AccountListProps) {
    const [years, setYears] = useState(0)

    return (
        <div>
            <div>
                <LabeledInput id="yearsForAllAccounts" type="number" label="Ansparzeit (Jahre)" value={`${years}`} onChange={v => setYears(parseInt(v))} />
            </div>
            <div id="account-list">
                {props.accounts.map(a => 
                    <AccountPanel key={a.id} account={a} yearsOverruled={years} onAccountUpdate={props.onAccountUpdate} onAccountDeletion={props.onAccountDeletion} />
                )}
            </div>
        </div>
    )
}

export default AccountList