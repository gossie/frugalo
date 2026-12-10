import type { SavingPlan } from "./api/openapi"

interface SavingPlanTableProps {
    savingPlan: SavingPlan
}

function SavingPlanTable(props: SavingPlanTableProps) {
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
            </div>
        </>
    )
}

export default SavingPlanTable