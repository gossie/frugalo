import { useCallback, useEffect, useState } from 'react'
import './App.css'
import AccountForm from './saving-phase/AccountForm'
import AccountList from './saving-phase/AccountList'
import { getAccounts, getRetirementPhase, logout } from './requests'
import PieChart from './PieChart'
import { currency } from './utils'
import type { Account, RetirementPhase as RP } from './api/accounts'
import { useNavigate } from 'react-router'
import { setNavigator } from './navigation'
import RetirementPhase from './retirement-phase/RetirementPhase'

function App() {
  const [accounts, setAccounts] = useState<Account[]>([])
  const [retirementPhase, setRetirementPhase] = useState<RP>()

  const navigate = useNavigate()

  useEffect(() => {
    setNavigator(navigate)
    return () => setNavigator(null)
  }, [navigate])

  const loadData = useCallback(() => {
    loadAccounts()
    loadRetirementPhase()
  }, [])

  const loadAccounts = useCallback(() => {
    getAccounts()
      .then(setAccounts)
  }, [])

  const loadRetirementPhase = useCallback(() => {
    getRetirementPhase()
      .then(setRetirementPhase)
  }, [])

  useEffect(() => {
    loadData()
  }, [loadData])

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
        <AccountList accounts={accounts} onAccountUpdate={loadData} onAccountDeletion={loadData} />
        <div>
          <div>
            <b>Vermögen: </b>{currency(accounts.map(a => a.balance).reduce((p, c) => p + c, 0))}
          </div>
          <div>
            <PieChart accounts={accounts} />
          </div>
        </div>
      </div>
      <RetirementPhase retirementPhase={retirementPhase} onRetirementPhaseUpdate={setRetirementPhase} />
    </>
  )
}

export default App
