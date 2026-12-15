import { useState, type SubmitEvent } from "react"
import { createAccount } from "../requests";
import type { Account } from "../api/accounts";

interface AccountFormProps {
    onAccountCreation: (a: Account) => void
}

function AccountForm(props: AccountFormProps) {
    const [name, setName] = useState("")

    const create = (ev: SubmitEvent<HTMLFormElement>) => {
        ev.preventDefault()
        createAccount(name)
            .then(account => {
                props.onAccountCreation(account)
                setName("")
            })
    }

    return (
        <div id="account-form">
            <form onSubmit={ev => create(ev)}>
                <div className="field">
                    <label htmlFor="accountName">Kontoname</label>
                    <input type="text" id="accountName" value={name} onChange={ev => setName(ev.target.value)}/>
                </div>
            </form>
        </div>
    )
}

export default AccountForm