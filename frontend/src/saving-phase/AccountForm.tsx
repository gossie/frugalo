import { useState, type SubmitEvent } from "react"
import { createAccount } from "../requests";
import { AccountType, type Account } from "../api/accounts";
import LabeledInput from "../controls/LabeledInput";

interface AccountFormProps {
    onAccountCreation: (a: Account) => void
}

function AccountForm(props: AccountFormProps) {
    const [name, setName] = useState("")
    const [type, setType] = useState<AccountType>()

    const create = (ev: SubmitEvent<HTMLFormElement>) => {
        ev.preventDefault()
        if (!name || !type) {
            return
        }

        createAccount(name, type)
            .then(account => {
                props.onAccountCreation(account)
                setName("")
                setType(undefined)
            })
    }

    return (
        <div id="account-form">
            <form onSubmit={ev => create(ev)}>
                <LabeledInput id="account-name" label="Kontoname" value={name} onChange={setName} />
                <div className="field">
                    <label htmlFor="account-type">Typ</label>
                    <select id="account-type">
                        <option></option>
                        { Object.values(AccountType).map(el => <option key={el}>{el}</option>) }
                    </select>
                </div>
                <button type="submit">Speichern</button>
            </form>
        </div>
    )
}

export default AccountForm