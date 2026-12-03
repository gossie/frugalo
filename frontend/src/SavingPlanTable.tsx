import { Chart } from "chart.js/auto"
import type { Account, SavingPlan } from "./model"
import { useEffect, useState } from "react";

interface SavingPlanTableProps {
    savingPlan: SavingPlan
}

function SavingPlanTable(props: SavingPlanTableProps) {
    const [accounts, setAccounts] = useState<Account[]>([])
    
    useEffect(() => {
        fetch("http://localhost:5000/accounts")
            .then(response => response.json())
            .then(setAccounts);
        
    }, [props.savingPlan])

    useEffect(() => {
        const chart = new Chart(
            document.getElementById("acquisitions") as any,
            {
                type: 'pie',
                data: {
                    labels: accounts.map(row => row.name),
                    datasets: [
                        {
                            label: 'Geldverteilung',
                            data: accounts.map(row => row.balance)
                        }
                    ]
                }
            }
        )
        return () => chart.destroy()
    }, [accounts])

    return (
        <>
            <div id="saving-plan">
                <table>
                    <thead>
                        <tr>
                            <th>Jahr</th><th>Kontostand</th>
                        </tr>
                    </thead>
                    <tbody>
                        {props.savingPlan.years.map(y => <tr key={y.counter}><td>{y.counter}</td><td className="balance">{y.balance}</td></tr>)}
                    </tbody>
                </table>
                <div>
                    <canvas id="acquisitions" />
                </div>
            </div>
        </>
    )
}

export default SavingPlanTable