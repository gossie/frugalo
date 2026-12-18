import { useCallback, useEffect, useState } from "react"
import type { Account } from "../api/accounts"
import { getAccounts } from "../requests"
import AccountForm from "./AccountForm"
import AccountList from "./AccountList"
import PieChart from "../PieChart"
import { currency } from "../utils"

function SavingPhase() {
    const [accounts, setAccounts] = useState<Account[]>([])

    const loadAccounts = useCallback(() => {
        getAccounts()
        .then(setAccounts)
    }, [])

    useEffect(() => {
        loadAccounts()
    }, [loadAccounts])

    const onCreation = (newAccount: Account) => {
        setAccounts(accounts => [...accounts, newAccount])
    }

    return (
        <>
            <h1>Ansparphase</h1>
            <AccountForm onAccountCreation={onCreation}/>
            <div className="horizontal evenly-distributed">
                <AccountList accounts={accounts} onAccountUpdate={loadAccounts} onAccountDeletion={loadAccounts} />
                <div>
                    <div>
                        <b>Vermögen: </b>{currency(accounts.map(a => a.balance).reduce((p, c) => p + c, 0))}
                    </div>
                    <div>
                        <PieChart accounts={accounts} />
                    </div>
                </div>
            </div>
        </>
    )
}

export default SavingPhase