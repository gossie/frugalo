import { Chart } from "chart.js/auto"
import type { SavingPlan } from "./model"
import { useEffect } from "react";

interface SavingPlanTableProps {
    savingPlan: SavingPlan
}

function SavingPlanTable(props: SavingPlanTableProps) {
    useEffect(() => {
        const data = [
            { account: "Depot", balance: 350000 },
            { account: "Tagesgeld", balance: 150000 },
            { account: "Festgeld", balance: 50000 },
            ];
            const chart = new Chart(
            document.getElementById("acquisitions") as any,
            {
                type: 'pie',
                data: {
                labels: data.map(row => row.account),
                datasets: [
                    {
                        label: 'Geldverteilung',
                        data: data.map(row => row.balance)
                        }
                    ]
                }
            }
        );
        return () => chart.destroy();
    }, [])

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