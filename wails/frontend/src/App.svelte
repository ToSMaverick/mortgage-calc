<script lang="ts">
  import { Window } from '@wailsio/runtime';
  import Slider from './Slider.svelte';
  import { type AmortizationEntry, CalculatorService } from '../bindings/mortgage-calculator-wails';

  // Svelte 5 Runes
  let propertyValue = $state(300000);
  let downPayment = $state(60000);
  let interestRate = $state(5.5);
  let loanTermYears = $state(30);
  let propertyTaxAnnual = $state(3000);
  let homeInsuranceAnnual = $state(1200);
  let pmiRate = $state(0.5);
  let hoaMonthly = $state(0);

  let showAmortization = $state(false);
  let numPaymentsToShow = $state(12);
  let isDark = $state(window.matchMedia('(prefers-color-scheme: dark)').matches);

  let payment = $state({
    principal_interest: 0,
    property_tax: 0,
    home_insurance: 0,
    pmi: 0,
    hoa: 0,
    total_monthly: 0
  });

  let stats = $state({
    ltv: 0,
    totalCost: 0,
    totalInterest: 0
  });

  let amortizationSchedule = $state<AmortizationEntry[]>([]);

  // Reactive calculations
  $effect(() => {
    if (downPayment > propertyValue) {
      downPayment = propertyValue;
    }
    
    const inputs = {
      property_value: propertyValue,
      down_payment: downPayment,
      loan_amount: propertyValue - downPayment,
      interest_rate: interestRate,
      loan_term_years: loanTermYears,
      property_tax_annual: propertyTaxAnnual,
      home_insurance_annual: homeInsuranceAnnual,
      pmi_rate: pmiRate,
      hoa_monthly: hoaMonthly
    };

    let cancelled = false;

    CalculatorService.CalculatePayment(inputs).then(res => {
      if (cancelled) return;
      payment = res;
      CalculatorService.CalculateTotalCost(res.principal_interest, inputs.loan_term_years).then(totalCost => {
        if (cancelled) return;
        stats.totalCost = totalCost;
        stats.totalInterest = totalCost - inputs.loan_amount;
      });
    });

    CalculatorService.CalculateLtv(propertyValue, inputs.loan_amount).then(res => {
      if (cancelled) return;
      stats.ltv = res;
    });

    if (showAmortization) {
      CalculatorService.GenerateAmortizationSchedule(inputs.loan_amount, interestRate, inputs.loan_term_years).then(res => {
        if (cancelled) return;
        amortizationSchedule = res;
      });
    }

    return () => {
      cancelled = true;
    };
  });

  $effect(() => {
    document.documentElement.classList.toggle('dark-theme', isDark);
    void (isDark ? Window.SetBackgroundColour(15, 24, 33, 255)
                 : Window.SetBackgroundColour(242, 246, 248, 255));
  });

  function reveal(node: HTMLElement) {
    node.scrollIntoView({ block: 'end' });
  }

  function formatCurrency(val: number) {
    return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(val);
  }

  let breakdown = $derived([
    { label: 'Principal & Interest', amount: payment.principal_interest, color: 'var(--accent)' },
    { label: 'Property Tax', amount: payment.property_tax, color: 'var(--blue)' },
    { label: 'Home Insurance', amount: payment.home_insurance, color: 'var(--gold)' },
    { label: 'PMI', amount: payment.pmi, color: 'var(--purple)' },
    { label: 'HOA Fee', amount: payment.hoa, color: 'var(--rose)' }
  ]);
</script>

<div class="shell tabular-nums">
  <header class="flex items-center justify-between">
    <h1>Mortgage Calculator</h1>
    <label class="flex items-center gap-3 cursor-pointer">
      Dark Mode
      <input type="checkbox" role="switch" bind:checked={isDark} />
    </label>
  </header>

  <main class="grid md:grid-cols-2 gap-5">
    <section class="panel inputs">
      <h2>Loan Information</h2>
      <Slider label="Property Value" min={50000} max={2000000} step={5000}
        bind:value={propertyValue} display={formatCurrency(propertyValue)} />
      <Slider label="Down Payment" max={propertyValue} step={1000}
        bind:value={downPayment} display={formatCurrency(downPayment)} />
      <div class="summary flex justify-between">
        <span>Down Payment <b>{(downPayment / propertyValue * 100).toFixed(1)}%</b></span>
        <span>Loan Amount <b>{formatCurrency(propertyValue - downPayment)}</b></span>
      </div>
      <Slider label="Interest Rate" max={15} step={0.125}
        bind:value={interestRate} display={interestRate.toFixed(3) + '%'} />
      <Slider label="Loan Term" min={1} max={40}
        bind:value={loanTermYears} display={loanTermYears + (loanTermYears === 1 ? ' year' : ' years')} />

      <h2>Additional Costs</h2>
      <Slider label="Property Tax" unit="annual" max={20000} step={100}
        bind:value={propertyTaxAnnual} display={formatCurrency(propertyTaxAnnual)} />
      <Slider label="Home Insurance" unit="annual" max={5000} step={50}
        bind:value={homeInsuranceAnnual} display={formatCurrency(homeInsuranceAnnual)} />
      <Slider label="PMI Rate" unit="annual" max={2} step={0.01}
        bind:value={pmiRate} display={pmiRate.toFixed(2) + '%'} />
      <Slider label="HOA Fee" unit="monthly" max={1000} step={10}
        bind:value={hoaMonthly} display={formatCurrency(hoaMonthly)} />
    </section>

    <div class="flex flex-col gap-5">
      <section class="panel overflow-hidden">
        <div class="hero flex items-center justify-between">
          <div>
            <h2>Total Monthly Payment</h2>
            <strong>{formatCurrency(payment.total_monthly)}</strong>
          </div>
          <svg aria-hidden="true" width="136" viewBox="0 0 136 84" fill="none"
            stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" stroke-linecap="round">
            <path d="M4 75h128M26 75V39L55 12l29 27v36M19 41 55 7l36 34M55 7h34l27 34H91M109 41v34M43 75V50h18v25M70 50h6v10h-6zM93 50h8v10h-8z"/>
            <circle cx="55" cy="33" r="6"/>
            <path d="M14 75V58m0 8c-13 0-5-23 0-23s13 23 0 23Zm106 9V55m0 11c-15 0-5-26 0-26s15 26 0 26Z"/>
          </svg>
        </div>
        <div class="details">
          <h2>Monthly Payment Breakdown</h2>
          <div class="bar flex overflow-hidden" aria-hidden="true">
            {#each breakdown as item}
              <span style:flex-grow={item.amount} style:background={item.color}></span>
            {/each}
          </div>
          <dl>
            {#each breakdown as item}
              <div>
                <dt><i style:background={item.color}></i>{item.label}</dt>
                <dd>{formatCurrency(item.amount)}</dd>
              </div>
            {/each}
          </dl>
        </div>
      </section>

      <section class="panel details grow">
        <h2>Loan Statistics</h2>
        <dl>
          <div><dt>Loan-to-Value (LTV)</dt><dd>{stats.ltv.toFixed(1)}%</dd></div>
          <div><dt>Total Loan Cost</dt><dd>{formatCurrency(stats.totalCost)}</dd></div>
          <div><dt>Total Interest</dt><dd>{formatCurrency(stats.totalInterest)}</dd></div>
        </dl>
        <button aria-expanded={showAmortization} onclick={() => showAmortization = !showAmortization}>
          {showAmortization ? 'Hide' : 'Show'} Amortization Schedule
          <svg aria-hidden="true" width="16" viewBox="0 0 16 16" class={{ 'rotate-180': showAmortization }}>
            <path d="m3 6 5 5 5-5" fill="none" stroke="currentColor" stroke-width="2"/>
          </svg>
        </button>
      </section>
    </div>
  </main>

  {#if showAmortization && amortizationSchedule.length}
    <section class="panel details schedule mt-5" {@attach reveal}>
      <div class="flex justify-between items-center mb-4">
        <h2>Amortization Schedule</h2>
        <div class="w-72">
          <Slider label="Number of payments" min={1} max={480}
            bind:value={numPaymentsToShow} display={String(numPaymentsToShow)} />
        </div>
      </div>
      <div class="overflow-auto max-h-[360px]">
        <table class="w-full text-right" aria-label="Amortization Schedule">
          <thead class="sticky top-0">
            <tr><th>Payment #</th><th>Payment</th><th>Principal</th><th>Interest</th><th>Balance</th></tr>
          </thead>
          <tbody>
            {#each amortizationSchedule.slice(0, numPaymentsToShow) as entry}
              <tr>
                <td>{entry.payment_number}</td>
                <td>{formatCurrency(entry.payment_amount)}</td>
                <td>{formatCurrency(entry.principal_payment)}</td>
                <td>{formatCurrency(entry.interest_payment)}</td>
                <td>{formatCurrency(entry.remaining_balance)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </section>
  {/if}
</div>
