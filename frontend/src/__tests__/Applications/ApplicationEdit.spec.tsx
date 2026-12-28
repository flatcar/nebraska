import '../../i18n/config';

import { act, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import ApplicationEdit from '../../components/Applications/ApplicationEdit';

const store = {
  updateApplication: vi.fn().mockResolvedValue(undefined),
  createApplication: vi.fn().mockResolvedValue(undefined),
};

vi.mock('../../stores/Stores', () => ({ applicationsStore: () => store }));

function renderEditor(productId: string | null, create = false) {
  const confirm = vi.spyOn(window, 'confirm').mockReturnValue(false);
  const onHide = vi.fn();
  const data = { id: 'app-1', name: 'Test app', product_id: productId };
  render(<ApplicationEdit show create={create} data={data} onHide={onHide} />);

  const input = screen.getByRole('textbox', { name: 'Product ID' });
  const button = screen.getByRole('button', { name: create ? 'add' : 'Update' });
  const submit = () => act(async () => fireEvent.click(button));
  const setId = (value: string) => fireEvent.change(input, { target: { value } });
  return { confirm, onHide, input, button, setId, submit };
}

describe('ApplicationEdit', () => {
  afterEach(() => {
    vi.restoreAllMocks();
    vi.clearAllMocks();
  });

  it.each(['io.example.B', ''])('asks before changing an existing ID to "%s"', async newId => {
    const { confirm, onHide, input, button, setId, submit } = renderEditor('io.example.A');
    setId(newId);
    await submit();

    expect(confirm).toHaveBeenCalledTimes(1);
    expect(confirm).toHaveBeenCalledWith(expect.stringMatching(/clients.*updates/i));
    expect(store.updateApplication).not.toHaveBeenCalled();
    expect(store.createApplication).not.toHaveBeenCalled();
    expect(onHide).not.toHaveBeenCalled();
    expect(input).toHaveProperty('value', newId);
    expect(button).toHaveProperty('disabled', false);

    fireEvent.change(screen.getByRole('textbox', { name: 'Description' }), {
      target: { value: 'Revised' },
    });
    confirm.mockReturnValue(true);
    await submit();

    expect(confirm).toHaveBeenCalledTimes(2);
    expect(store.updateApplication).toHaveBeenCalledTimes(1);
    expect(store.updateApplication).toHaveBeenCalledWith('app-1', {
      name: 'Test app',
      description: 'Revised',
      product_id: newId,
    });
    expect(onHide).toHaveBeenCalledTimes(1);
  });

  it.each(['io.example.A', '', null])(
    'saves an edit from %j to io.example.A without prompting',
    async oldId => {
      const { confirm, setId, submit } = renderEditor(oldId);
      fireEvent.change(screen.getByRole('textbox', { name: 'Description' }), {
        target: { value: 'Revised' },
      });
      setId('io.example.A');
      await submit();

      expect(confirm).not.toHaveBeenCalled();
      expect(store.updateApplication).toHaveBeenCalledTimes(1);
      expect(store.updateApplication).toHaveBeenCalledWith(
        'app-1',
        expect.objectContaining({ description: 'Revised', product_id: 'io.example.A' })
      );
    }
  );

  it('creates an application without prompting', async () => {
    const { confirm, setId, submit } = renderEditor(null, true);
    setId('io.example.A');
    await submit();

    expect(confirm).not.toHaveBeenCalled();
    expect(store.createApplication).toHaveBeenCalledTimes(1);
    expect(store.updateApplication).not.toHaveBeenCalled();
  });

  it('validates the ID before prompting', async () => {
    const { confirm, setId, submit } = renderEditor('io.example.A');
    setId('invalid');
    await submit();

    expect(screen.getByText(/Must be a reverse domain ID/)).toBeTruthy();
    expect(confirm).not.toHaveBeenCalled();
    expect(store.updateApplication).not.toHaveBeenCalled();
  });
});
