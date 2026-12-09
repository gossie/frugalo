import { useCallback, useEffect, useState } from 'react'
import './App.css'
import type { Account } from './model'
import AccountForm from './AccountForm'
import AccountList from './AccountList'
import { getAccounts } from './requests'
import PieChart from './PieChart'

function App() {
  const [accounts, setAccounts] = useState<Account[]>([])

  const loadAccounts = useCallback(() => {
    getAccounts()
      .then(setAccounts)
  }, [])

  useEffect(() => loadAccounts(), [loadAccounts])

  return (
    <>
      <AccountForm onAccountCreation={loadAccounts}/>
      <h1>Ansparphase</h1>
      <AccountList accounts={accounts} onAccountDeletion={loadAccounts} />
      <div>
        <b>Vermögen: </b>{Math.round(accounts.map(a => a.balance).reduce((p, c) => p + c, 0) * 100) / 100} €
      </div>
      <div>
        <PieChart accounts={accounts} />
      </div>
      <h1>Entsparphase</h1>
    </>
  )
}

export default App
