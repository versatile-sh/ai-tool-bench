import type { ReactNode } from 'react'
import './tabs.css'

export type Option = { value: string; label: ReactNode }

/** One choice out of a few, in the segmented control of the family. It works without a script when `value` is left out, which the kit's control does not. */
export function Segmented({
  name,
  legend,
  options,
  value,
  onChange,
}: {
  name: string
  legend: string
  options: Option[]
  value?: string
  onChange?: (value: string) => void
}) {
  return (
    <fieldset className="f-choice k-segmented">
      <legend>{legend}</legend>
      {options.map((option, index) => (
        <label key={option.value} className="k-segment">
          <input
            type="radio"
            name={name}
            value={option.value}
            {...(value === undefined
              ? { defaultChecked: index === 0 }
              : { checked: value === option.value, onChange: () => onChange?.(option.value) })}
          />
          {option.label}
        </label>
      ))}
    </fieldset>
  )
}
