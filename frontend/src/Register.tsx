import { useState, type SubmitEvent } from "react"
import LabeledInput from "./controls/LabeledInput"
import { Link, useNavigate } from "react-router"
import { register } from "./requests"
import type { RegisterError } from "./api/user"
import type { ResponseError } from "./api/accounts"

function Register() {
    const [email, setEmail] = useState("")
    const [password, setPasswort] = useState("")
    const [passwordConfirm, setPasswortConfirm] = useState("")
    const [errorMsg, setErrorMsg] = useState("")
    const navigate = useNavigate()

    const performRegistration = (ev: SubmitEvent) => {
        ev.preventDefault()

        setErrorMsg("")
        register(email, password, passwordConfirm)
            .then(() => navigate("/login"))
            .catch((err: ResponseError) => err.response.json()
                .then((err: RegisterError) => setErrorMsg(err.msg)))
    }

    return (
        <div>
            <div>
                <Link to="/login">Zum Login</Link>
            </div>
            <form onSubmit={performRegistration}>
                <LabeledInput id="email" label="E-Mail" value={email} onChange={setEmail} />
                <LabeledInput id="password" type="password" label="Passwort" value={password} onChange={setPasswort} />
                <LabeledInput id="passwordConfirm" type="password" label="Passwort wiederholen" value={passwordConfirm} onChange={setPasswortConfirm} />
                <button type="submit">Restrieren</button>
                <div className="error">{errorMsg}</div>
            </form>
        </div>
    )
}

export default Register