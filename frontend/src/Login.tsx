import { useState, type SubmitEvent } from "react"
import LabeledInput from "./controls/LabeledInput"
import { login } from "./requests"
import { Link, useNavigate } from "react-router"
import type { LoginError, ResponseError } from "./api/user"

function Login() {
    const [email, setEmail] = useState("")
    const [password, setPasswort] = useState("")
    const [errorMsg, setErrorMsg] = useState("")
    const navigate = useNavigate()

    const performLogin = (ev: SubmitEvent) => {
        ev.preventDefault()

        setErrorMsg("")
        login(email, password)
            .then(() => navigate("/frugalo/saving-phase"))
            .catch((err: ResponseError) => err.response.json()
                .then((err: LoginError) => setErrorMsg(err.msg)))
    }

    return (
        <div>
            <div>
                <Link to="/register">Zur Registrierung</Link>
            </div>
            <form onSubmit={performLogin}>
                <LabeledInput id="email" label="E-Mail" value={email} onChange={setEmail} />
                <LabeledInput id="password" type="password" label="Passwort" value={password} onChange={setPasswort} />
                <button type="submit">Login</button>
                <div className="error">{errorMsg}</div>
            </form>
        </div>
    )
}

export default Login