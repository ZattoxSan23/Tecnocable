export function scheduleChangeBody<T>(order: T, parts: number, exclusive: boolean, adjustExisting: boolean, requestId?: string) {
  return {
    order,
    parts: exclusive || !adjustExisting ? 0 : parts,
    preserve: !exclusive && !adjustExisting,
    auto_transfer: !exclusive && !adjustExisting,
    new_hour_parts: 0,
    exclusive,
    ...(requestId ? { request_id: requestId } : {}),
  };
}

export function quotaScheduleBody<T>(order: T, requestId: string) {
  return { order, parts: 0, preserve: false, auto_transfer: false, new_hour_parts: 0, exclusive: false, request_id: requestId };
}
