import type { RetirementYear } from "../api/accounts"
import { currency } from "../utils"

interface RetirementYearsProps {
    years: RetirementYear[]
} 

function RetirementYears(props: RetirementYearsProps) {
    return (
        <div>
            {props.years.length > 0 &&
                <table border={1}>
                    <thead>
                        <tr>
                            <th>Jahr</th>
                            {props.years[0].accounts.map(a => <th key={a.name}>{a.name}</th>)}
                            <th>Gesamtvermögen</th>
                        </tr>
                    </thead>
                    <tbody>
                        { props.years.map((y, i) =>
                            <tr key={i}>
                                <td>{i+1}</td>
                                {y.accounts.map(a => <td key={a.name}>{currency(a.balance)}</td>)}
                                <td>{currency(y.totalBalance)}</td>
                            </tr>
                        )}
                    </tbody>
                </table>
            }
        </div>
    )
}

export default RetirementYears