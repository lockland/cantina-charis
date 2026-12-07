import { Button, Group, Modal, type ModalProps } from "@mantine/core"
import { useMediaQuery } from "../hooks"
import { appModalStyles } from "./appModalStyles"

type AppModalProps = ModalProps

export function AppModal({ children, fullScreen, styles, ...props }: AppModalProps) {
  const isMobile = useMediaQuery("(max-width: 787px)")
  const baseStyles = appModalStyles()

  return (
    <Modal
      centered
      size="sm"
      radius="md"
      padding="lg"
      overlayProps={{ opacity: 0.35, blur: 0 }}
      transitionProps={{ transition: "fade", duration: 150 }}
      fullScreen={fullScreen ?? isMobile}
      styles={{
        ...baseStyles,
        ...(typeof styles === "object" && styles !== null ? styles : {}),
      }}
      {...props}
    >
      {children}
    </Modal>
  )
}

interface ModalFooterActionsProps {
  cancelLabel?: string
  confirmLabel: string
  onCancel?: () => void
  confirmLoading?: boolean
  cancelDisabled?: boolean
  confirmDisabled?: boolean
  confirmType?: "button" | "submit"
}

const cancelButtonStyles = {
  root: {
    backgroundColor: "#ffffff",
    color: "#1e293b",
    border: "none",
    "&:hover": {
      backgroundColor: "#f1f5f9",
    },
  },
}

export function ModalFooterActions({
  cancelLabel = "Voltar",
  confirmLabel,
  onCancel,
  confirmLoading,
  cancelDisabled,
  confirmDisabled,
  confirmType = "submit",
}: ModalFooterActionsProps) {
  return (
    <Group position="right" mt="md" spacing="xs">
      {onCancel ? (
        <Button
          type="button"
          variant="default"
          size="sm"
          onClick={onCancel}
          disabled={cancelDisabled}
          styles={cancelButtonStyles}
        >
          {cancelLabel}
        </Button>
      ) : null}
      <Button
        type={confirmType}
        size="sm"
        loading={confirmLoading}
        disabled={confirmDisabled}
        data-autofocus
      >
        {confirmLabel}
      </Button>
    </Group>
  )
}