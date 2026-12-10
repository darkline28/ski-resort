import { request } from './client';

export interface EquipmentUnit {
  id: number;
  equipment_id: number;
  inventory_number: string;
  size: string;
  status: string;
}

export interface EquipmentEvent {
  id: number;
  action: string;
  occurred_at: string;
  previous_status?: string;
  new_status?: string;
  booking_id?: number;
  reason?: string;
  actor_user_id?: number;
}

export interface Interval {
  starts_at: string;
  ends_at: string;
}
export interface TimeOffInput extends Interval { reason?: string }
export interface TimeOff extends TimeOffInput { id: number }

export interface Calendar {
  schedules: (Interval & { id: number })[];
  bookings: (Interval & { id: number; service_name: string; client_name: string; status: string })[];
  free: Interval[];
  time_off: TimeOff[];
}

export const resortApi = {
  dashboard: <T>() => request<T>('/admin/dashboard'),
  units: () => request<EquipmentUnit[]>('/admin/equipment/units'),
  history: (id: number) => request<EquipmentEvent[]>(`/admin/equipment/units/${id}/history`),
  replaceUnit: (id: number, body: { old_unit_id: number; new_unit_id: number; reason: string }) =>
    request<unknown>(`/admin/equipment-bookings/${id}/replace-unit`, { method: 'POST', body }),
  calendar: (date: string) => request<Calendar>('/instructor/calendar', {
    query: { date_from: date, date_to: date },
  }),
  saveTimeOff: (body: TimeOffInput, id?: number) => id == null
    ? request<TimeOff>('/instructor/time-off', { method: 'POST', body })
    : request<TimeOff>(`/instructor/time-off/${id}`, { method: 'PUT', body }),
  deleteTimeOff: (id: number) =>
    request<void>(`/instructor/time-off/${id}`, { method: 'DELETE' }),
};
