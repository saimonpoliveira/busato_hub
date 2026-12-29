import { Button, Tooltip } from 'antd';
import type { ButtonProps } from 'antd';
import type { ReactNode } from 'react';
import type { DbNavigatorIconPosition } from '../preferences/dbRecordNavigatorPreferences';
import { DB_NAVIGATOR_LABELED_BUTTON_MIN_HEIGHT } from '../preferences/dbRecordNavigatorPreferences';

interface NavigatorActionButtonProps {
  label: string;
  tooltip: string;
  icon?: ReactNode;
  showLabels: boolean;
  iconPosition: DbNavigatorIconPosition;
  size?: ButtonProps['size'];
  disabled?: boolean;
  loading?: boolean;
  danger?: boolean;
  type?: ButtonProps['type'];
  onClick?: () => void;
  onMouseDown?: ButtonProps['onMouseDown'];
}

export function NavigatorActionButton({
  label,
  tooltip,
  icon,
  showLabels,
  iconPosition,
  size = 'small',
  disabled,
  loading,
  danger,
  type,
  onClick,
  onMouseDown,
}: NavigatorActionButtonProps) {
  const labeledMinHeight = DB_NAVIGATOR_LABELED_BUTTON_MIN_HEIGHT[size === 'middle' ? 'middle' : 'small'];
  const labeledButtonStyle = showLabels
    ? {
        minHeight: labeledMinHeight,
        display: 'inline-flex' as const,
        alignItems: 'center' as const,
        justifyContent: 'center' as const,
      }
    : undefined;

  const commonProps = {
    size,
    disabled,
    loading,
    danger,
    type,
    onClick,
    onMouseDown,
    'aria-label': label,
  };

  if (!icon) {
    return (
      <Tooltip title={tooltip}>
        <Button {...commonProps} className={showLabels ? 'db-record-navigator__button--labeled' : undefined} style={labeledButtonStyle}>
          {label}
        </Button>
      </Tooltip>
    );
  }

  if (!showLabels) {
    return (
      <Tooltip title={tooltip}>
        <Button {...commonProps} icon={icon} />
      </Tooltip>
    );
  }

  if (iconPosition === 'top' || iconPosition === 'bottom') {
    return (
      <Tooltip title={tooltip}>
        <Button
          {...commonProps}
          className="db-record-navigator__button--labeled db-record-navigator__button--stacked"
          style={labeledButtonStyle}
        >
          <span className="db-record-navigator__stack">
            {iconPosition === 'top' ? (
              <>
                <span className="db-record-navigator__icon">{icon}</span>
                <span className="db-record-navigator__label">{label}</span>
              </>
            ) : (
              <>
                <span className="db-record-navigator__label">{label}</span>
                <span className="db-record-navigator__icon">{icon}</span>
              </>
            )}
          </span>
        </Button>
      </Tooltip>
    );
  }

  return (
    <Tooltip title={tooltip}>
      <Button
        {...commonProps}
        className="db-record-navigator__button--labeled db-record-navigator__button--inline"
        style={labeledButtonStyle}
        icon={icon}
        iconPosition={iconPosition}
      >
        {label}
      </Button>
    </Tooltip>
  );
}
