import { Chart } from "chart.js/auto"
import type { Account } from "./api/accounts"
import { useEffect } from "react"

interface ChartProps {
    accounts: Account[]
}

function PieChart(props: ChartProps) {

    useEffect(() => {
        const chart = new Chart(
            document.getElementById("distribution") as any,
            {
                type: 'pie',
                data: {
                    labels: props.accounts.map(row => row.name),
                    datasets: [
                        {
                            label: 'Geldverteilung',
                            data: props.accounts.map(row => row.balance)
                        }
                    ]
                }
            }
        )
        return () => chart.destroy()
    }, [props.accounts])

    return (
        <div id="chart-wrapper">
            <canvas id="distribution"></canvas>
        </div>
    )
}

export default PieChart