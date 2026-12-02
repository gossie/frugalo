import { useState } from 'react'
import './App.css'

interface Year {
  counter: number;
  balance: number;
}

interface SavingPlan {
  years: Year[];
}

function App() {
  const [startBalance, setStartBalance] = useState(0);
  const [monthlySavings, setMonthlySavings] = useState(0);
  const [interest, setInterest] = useState(0);
  const [years, setYears] = useState(0);

  const [savingPlan, setSavingPlan] = useState<SavingPlan>();

  const calculate = () => {
    fetch("http://localhost:8080/calculate", {
      method: "POST",
      body: JSON.stringify({
        startBalance: startBalance,
        monthlySavings: monthlySavings,
        interest: interest / 100,
        years: years
      })
    })
    .then(response => response.json())
    .then(setSavingPlan)
    .catch(err => console.error(err));
  };

  return (
    <>
      <section id="center">
        <div className="field">
          <label htmlFor="startBalance">Startkapital</label>
          <input id="startBalance" type="number" value={startBalance} onChange={(ev) => setStartBalance(Number(ev.target.value))}></input>
        </div>
        <div className="field">
          <label htmlFor="monthlySavings">Monatliche Sparrate</label>
          <input id="monthlySavings" type="number" value={monthlySavings} onChange={(ev) => setMonthlySavings(Number(ev.target.value))}></input>
        </div>
        <div className="field">
          <label htmlFor="interest">Zinsen</label>
          <input id="interest" type="number" value={interest} onChange={(ev) => setInterest(Number(ev.target.value))}></input>
        </div>
        <div className="field">
          <label htmlFor="interest">Jahre</label>
          <input id="years" type="number" value={years} onChange={(ev) => setYears(Number(ev.target.value))}></input>
        </div>
        <div className="button-row">
          <button onClick={calculate}>Berechnen</button>
        </div>
      </section>
      {
        savingPlan && 
        <table>
          <tr><th>Jahr</th><th>Kontostand</th></tr>
          {savingPlan.years.map(y => <tr key={y.counter}><td>{y.counter}</td><td>{Math.round(y.balance * 100) / 100} €</td></tr>)}
        </table>
      }
    </>
  )
}

export default App
