import { AlertDialog, Button, Flex } from '@radix-ui/themes'
import { createContext, useCallback, useContext, useRef, useState, type ReactNode } from 'react'

type ConfirmOptions = {
  title: ReactNode;
  content: ReactNode;
  confirmText?: string;
  cancelText?: string;
  extraText?: string;
  hideConfirmButton?: boolean
  hideCancelButton?: boolean
};

type ConfirmResult = boolean | 'extra';

type PendingConfirm = ConfirmOptions & {
  resolve: (value: ConfirmResult) => void;
};

const ConfirmContext = createContext<
  ((options: ConfirmOptions) => Promise<ConfirmResult>) | null
>(null);

export function ConfirmProvider({
  children,
}: {
  children: ReactNode;
}) {
  const [current, setCurrent] = useState<PendingConfirm | null>(null);
  const queue = useRef<PendingConfirm[]>([]);

  const confirm = useCallback(
    (options: ConfirmOptions) => {
      return new Promise<ConfirmResult>((resolve) => {
        const item = { ...options, resolve };

        if (current) {
          queue.current.push(item);
        } else {
          setCurrent(item);
        }
      });
    },
    [current],
  );

  const finish = (result: ConfirmResult) => {
    if (!current) return;

    current.resolve(result);
    setCurrent(null);

    const next = queue.current.shift();

    if (next) {
      setTimeout(() => {
        setCurrent(next);
      }, 0);
    }
  };

  return (
    <ConfirmContext.Provider value={confirm}>
      {children}

      <AlertDialog.Root
        open={Boolean(current)}
        onOpenChange={(open) => {
          if (!open) finish(false);
        }}
      >
        <AlertDialog.Content maxWidth="300px">
          <AlertDialog.Title size={"2"}>{current?.title}</AlertDialog.Title>

          <AlertDialog.Description size="2">
            {current?.content}
          </AlertDialog.Description>

          <Flex direction="column" gap="2" mt="4" width="100%">
            {!current?.hideConfirmButton && (
              <AlertDialog.Action>
                <Button
                  className="w-full"
                  variant="solid"
                  color="red"
                  onClick={() => finish(true)}
                >
                  {current?.confirmText ?? "Confirm"}
                </Button>
              </AlertDialog.Action>
            )}
            {current?.extraText && (
              <Button
                className="w-full"
                variant="soft"
                color="gray"
                onClick={() => finish('extra')}
              >
                {current.extraText}
              </Button>
            )}
            {!current?.hideCancelButton && (
              <AlertDialog.Cancel>
                <Button
                  className="w-full"
                  variant="soft"
                  color="gray"
                  onClick={() => finish(false)}
                >
                  {current?.cancelText ?? "Cancel"}
                </Button>
              </AlertDialog.Cancel>
            )}
          </Flex>
        </AlertDialog.Content>
      </AlertDialog.Root>
    </ConfirmContext.Provider>
  );
}

export function useConfirm() {
  const confirm = useContext(ConfirmContext)

  if (!confirm) {
    throw new Error("useConfirm must be used inside ConfirmProvider")
  }

  return confirm
}
