import { useCallback, useEffect, useState } from 'react'
import './App.css'
import AccountForm from './saving-phase/AccountForm'
import AccountList from './saving-phase/AccountList'
import { getAccounts, logout } from './requests'
import PieChart from './PieChart'
import { currency } from './utils'
import type { Account } from './api/accounts'
import { useNavigate } from 'react-router'
import { setNavigator } from './navigation'

function App() {
  const [accounts, setAccounts] = useState<Account[]>([])
  const navigate = useNavigate()

  useEffect(() => {
    setNavigator(navigate)
    return () => setNavigator(null)
  }, [navigate])

  const loadAccounts = useCallback(() => {
    console.log("loading accounts")
    getAccounts()
      .then((a) => {
        console.log("setting accounts")
        setAccounts(a)
      })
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
      <AccountList accounts={accounts} onAccountUpdate={loadAccounts} onAccountDeletion={loadAccounts} />
      <div>
        <b>Vermögen: </b>{currency(accounts.map(a => a.balance).reduce((p, c) => p + c, 0))}
      </div>
      <div>
        <PieChart accounts={accounts} />
      </div>
      <h1>Entsparphase</h1>
    </>
  )
}

export default App
