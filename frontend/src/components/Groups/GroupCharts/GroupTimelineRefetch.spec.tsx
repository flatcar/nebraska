import '../../../i18n/config.ts';

import { StyledEngineProvider, ThemeProvider } from '@mui/material/styles';
import { act, render, screen, within } from '@testing-library/react';
import { ReactNode } from 'react';
import { describe, expect, it, vi } from 'vitest';

import { Group } from '../../../api/apiDataTypes';
import themes from '../../../lib/themes';
import { groupChartStoreContext } from '../../../stores/Stores';
import StatusCountTimeline from './StatusCountTimeline';
import { Duration } from './TimelineChart';
import VersionCountTimeline from './VersionCountTimeline';

vi.mock('./TimelineChart', () => ({
  default: (props: { data: any[]; keys: string[] }) => (
    <div data-testid="timeline-chart">
      {props.data.map(entry => (
        <div key={entry.timestamp}>
          {entry.timestamp}
          {props.keys.map(key => (
            <span key={key}>
              <span>{key}</span>:{entry[key]}
            </span>
          ))}
        </div>
      ))}
    </div>
  ),
}));

const duration: Duration = {
  displayValue: '1 day',
  queryValue: '1d',
  disabled: false,
};

function deferredTimeline<T>() {
  let resolve: (value: T) => void = () => {};
  const promise = new Promise<T>(res => {
    resolve = res;
  });

  return { promise, resolve };
}

function makeGroup(id: string, name: string): Group {
  return {
    id,
    name,
    description: '',
    created_ts: '2026-01-01T00:00:00Z',
    rollout_in_progress: false,
    application_id: 'app-1',
    channel_id: null,
    policy_updates_enabled: false,
    policy_safe_mode: false,
    policy_office_hours: false,
    policy_timezone: null,
    policy_period_interval: '',
    policy_max_updates_per_period: 0,
    policy_update_timeout: '',
    channel: {
      id: `channel-${id}`,
      name: 'stable',
      color: '#000000',
      created_ts: '2026-01-01T00:00:00Z',
      application_id: 'app-1',
      package_id: null,
      package: null,
      arch: 1,
    },
    track: 'stable',
  };
}

function wrapWithStore(ui: ReactNode, store: object) {
  const ChartStoreContext = groupChartStoreContext();

  return (
    <StyledEngineProvider injectFirst>
      <ThemeProvider theme={themes['light']}>
        <ChartStoreContext.Provider value={store as any}>{ui}</ChartStoreContext.Provider>
      </ThemeProvider>
    </StyledEngineProvider>
  );
}

const alpha = makeGroup('group-alpha', 'Alpha');
const beta = makeGroup('group-beta', 'Beta');
const timestamp = '2026-01-01T00:00:00Z';

describe.each([
  {
    name: 'version',
    Timeline: VersionCountTimeline,
    method: 'getGroupVersionCountTimeline',
    alphaData: { [timestamp]: { '1.0.0': 3 } },
    betaData: { [timestamp]: { '2.0.0': 5 } },
    getResults: () => within(screen.getByTestId('timeline-chart')),
  },
  {
    name: 'status',
    Timeline: StatusCountTimeline,
    method: 'getGroupStatusCountTimeline',
    alphaData: { [timestamp]: { 4: { '1.0.0': 3 } } },
    betaData: { [timestamp]: { 8: { '2.0.0': 5 } } },
    getResults: () => within(screen.getByRole('table')),
  },
])('$name timeline', ({ Timeline, method, alphaData, betaData, getResults }) => {
  function setup() {
    const first = deferredTimeline<typeof alphaData>();
    const second = deferredTimeline<typeof betaData>();
    const fetchTimeline = vi.fn((_appID: string, groupID: string) =>
      groupID === alpha.id ? first.promise : second.promise
    );
    const store = { [method]: fetchTimeline };
    const view = (group: Group) =>
      wrapWithStore(
        <Timeline group={group} duration={duration} isAnimationActive={false} />,
        store
      );
    const { rerender } = render(view(alpha));

    return {
      fetchTimeline,
      select: (group: Group) => rerender(view(group)),
      resolveAlpha: () => act(async () => first.resolve(alphaData)),
      resolveBeta: () => act(async () => second.resolve(betaData)),
    };
  }

  it('clears the previous chart while refetching for a new group with the same duration', async () => {
    const { fetchTimeline, select, resolveAlpha, resolveBeta } = setup();
    expect(fetchTimeline).toHaveBeenCalledWith('app-1', alpha.id, '1d');
    await resolveAlpha();
    expect(screen.getByTestId('timeline-chart')).toBeTruthy();
    expect(getResults().getByText('1.0.0')).toBeTruthy();

    select(beta);
    expect(fetchTimeline).toHaveBeenCalledWith('app-1', beta.id, '1d');
    expect(screen.queryByTestId('timeline-chart')).toBeNull();
    expect(screen.queryByRole('table')).toBeNull();

    await resolveBeta();
    expect(screen.getByTestId('timeline-chart')).toBeTruthy();
    expect(getResults().getByText('2.0.0')).toBeTruthy();
    expect(getResults().queryByText('1.0.0')).toBeNull();
  });

  it('does not refetch when only the group object reference changes', async () => {
    const { fetchTimeline, select, resolveAlpha } = setup();
    await resolveAlpha();
    select({ ...alpha, channel: { ...alpha.channel } });
    expect(fetchTimeline).toHaveBeenCalledTimes(1);
    expect(getResults().getByText('1.0.0')).toBeTruthy();
  });

  it('ignores stale responses after the selected group changes', async () => {
    const { select, resolveAlpha, resolveBeta } = setup();
    select(beta);
    await resolveBeta();
    expect(getResults().getByText('2.0.0')).toBeTruthy();

    await resolveAlpha();
    expect(getResults().getByText('2.0.0')).toBeTruthy();
    expect(getResults().queryByText('1.0.0')).toBeNull();
  });
});
