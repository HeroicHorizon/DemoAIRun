interface Props {
  message: string;
  onConfirm: () => void;
  onCancel: () => void;
}

export default function ConfirmDialog({ message, onConfirm, onCancel }: Props) {
  return (
    <div className="overlay">
      <div role="dialog" aria-modal="true" aria-label="Confirm" className="dialog">
        <p>{message}</p>
        <button className="danger" onClick={onConfirm}>Confirm</button>
        <button onClick={onCancel}>Cancel</button>
      </div>
    </div>
  );
}
