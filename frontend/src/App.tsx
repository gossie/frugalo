import { useCallback, useEffect, useState } from 'react'
import './App.css'
import AccountForm from './saving-phase/AccountForm'
import AccountList from './saving-phase/AccountList'
import { getAccounts, getRetirementPhase, logout } from './requests'
import PieChart from './PieChart'
import { currency } from './utils'
import type { Account, RetirementPhase } from './api/accounts'
import { useNavigate } from 'react-router'
import { setNavigator } from './navigation'
import RetirementForm from './retirement-phase/RetirementForm'

function App() {
  const [accounts, setAccounts] = useState<Account[]>([])
  const [retirementPhase, setRetirementPhase] = useState<RetirementPhase>()

  const navigate = useNavigate()

  useEffect(() => {
    setNavigator(navigate)
    return () => setNavigator(null)
  }, [navigate])

  const loadAccounts = useCallback(() => {
    getAccounts()
      .then(setAccounts)

    getRetirementPhase()
      .then(setRetirementPhase)
  }, [])

  useEffect(() => {
    loadAccounts()
  }, [loadAccounts])

  const performLogout = () => {
    logout()
      .then(() => navigate("/"))
  }

  const onCreation = (newAccount: Account) => {
    setAccounts(accounts => [...accounts, newAccount])
  }

  return (
    <>
      <div><button onClick={performLogout}>Logout</button></div>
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
      <h1>Entsparphase</h1>
      { retirementPhase && <RetirementForm retirementPhase={retirementPhase} /> }
    </>
  )
}

export default App
