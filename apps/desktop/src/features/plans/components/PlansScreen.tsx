import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import type { Plan, PlanAggregate } from '@visual-coordinator/contracts';
import { getPlan, listPlans } from '../services/plans';
import { PlanGraph } from './PlanGraph';

export function PlansScreen() {
  const [selected, setSelected] = useState<string>();
  const plansQuery = useQuery<Plan[]>({
    queryKey: ['plans'],
    queryFn: listPlans,
    refetchInterval: 5000,
  });
  const plans = plansQuery.data ?? [];

  useEffect(() => {
    setSelected((current) =>
      current && plans.some((plan) => plan.id === current) ? current : plans[0]?.id,
    );
  }, [plans]);

  const aggregateQuery = useQuery<PlanAggregate>({
    queryKey: ['plans', selected],
    queryFn: () => getPlan(selected!),
    enabled: Boolean(selected),
    refetchInterval: 5000,
  });
  const aggregate = aggregateQuery.data;
  const error = plansQuery.error ?? aggregateQuery.error;
  const errorMessage = error
    ? error instanceof Error
      ? error.message
      : 'Não foi possível consultar o plano'
    : undefined;
  return (
    <main className="min-h-screen bg-slate-950 p-6 text-slate-100">
      <header className="mb-6">
        <p className="text-sm text-slate-400">Visual Coordinator</p>
        <h1 className="text-3xl font-semibold">Planos</h1>
      </header>
      {errorMessage && (
        <p className="mb-4 rounded-lg border border-red-900 bg-red-950/50 p-3 text-red-200">
          {errorMessage}
        </p>
      )}
      <div className="grid gap-6 lg:grid-cols-[280px_1fr]">
        <aside className="rounded-xl border border-slate-800 bg-slate-900 p-3">
          <h2 className="mb-3 px-2 text-sm font-semibold uppercase tracking-wide text-slate-400">
            Projetos
          </h2>
          {plans.length === 0 && <p className="p-2 text-sm text-slate-500">Nenhum plano criado.</p>}
          {plans.map((plan) => (
            <button
              key={plan.id}
              onClick={() => setSelected(plan.id)}
              className={`mb-2 w-full rounded-lg p-3 text-left ${selected === plan.id ? 'bg-slate-700' : 'bg-slate-800/60 hover:bg-slate-800'}`}
            >
              <span className="block font-medium">{plan.title}</span>
              <span className="text-xs text-slate-400">{plan.status}</span>
            </button>
          ))}
        </aside>
        <section>
          {aggregate ? (
            <>
              <div className="mb-4 flex items-end justify-between">
                <div>
                  <h2 className="text-2xl font-semibold">{aggregate.plan.title}</h2>
                  <p className="text-slate-400">{aggregate.plan.description || 'Sem descrição'}</p>
                </div>
                <span className="rounded-full bg-slate-800 px-3 py-1 text-sm">
                  {aggregate.plan.status}
                </span>
              </div>
              <PlanGraph aggregate={aggregate} />
              <div className="mt-4 rounded-xl border border-slate-800 bg-slate-900 p-4">
                <h3 className="mb-3 font-semibold">Eventos</h3>
                {aggregate.events.length === 0 ? (
                  <p className="text-sm text-slate-500">Nenhum evento.</p>
                ) : (
                  <ul className="space-y-2 text-sm">
                    {aggregate.events
                      .slice()
                      .reverse()
                      .map((event) => (
                        <li
                          key={event.id}
                          className="flex justify-between gap-4 border-b border-slate-800 pb-2"
                        >
                          <span>{event.type}</span>
                          <time className="text-slate-500">
                            {new Date(event.created_at).toLocaleString()}
                          </time>
                        </li>
                      ))}
                  </ul>
                )}
              </div>
            </>
          ) : (
            <div className="rounded-xl border border-dashed border-slate-700 p-12 text-center text-slate-500">
              Selecione um plano para visualizar o fluxo.
            </div>
          )}
        </section>
      </div>
    </main>
  );
}
