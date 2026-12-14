import { useCallback, useEffect, useState } from 'react'
import './App.css'
import AccountForm from './saving-phase/AccountForm'
import AccountList from './saving-phase/AccountList'
import { getAccounts } from './requests'
import PieChart from './PieChart'
import { currency } from './utils'
import type { Account } from './api/accounts'

function App() {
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
