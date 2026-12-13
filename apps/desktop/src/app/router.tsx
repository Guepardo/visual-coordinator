import { Navigate, Route, Routes } from 'react-router-dom';
import { PlanDetailPage, PlansOverviewPage, TaskDetailPage } from '@/features/plans';
import { AppLayout } from './AppLayout';
import { NotFoundPage } from './NotFoundPage';

export function AppRouter() {
  return (
    <Routes>
      <Route element={<AppLayout />}>
        <Route index element={<Navigate to="/plans" replace />} />
        <Route path="/plans" element={<PlansOverviewPage />} />
        <Route path="/plans/:planId" element={<PlanDetailPage />} />
        <Route path="/plans/:planId/tasks/:taskId" element={<TaskDetailPage />} />
        <Route path="*" element={<NotFoundPage />} />
      </Route>
    </Routes>
  );
}
