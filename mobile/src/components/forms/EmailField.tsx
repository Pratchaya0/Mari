import { forwardRef } from 'react';
import { TextInput, StyleSheet, TextInputProps, View, Text } from 'react-native';

type EmailFieldProps = TextInputProps & {
  label?: string;
  error?: string;
};

export const EmailField = forwardRef<TextInput, EmailFieldProps>(
  ({ label = 'Email', error, style, ...rest }, ref) => {
    return (
      <View style={styles.container}>
        <Text style={styles.label}>{label}</Text>
        <TextInput
          ref={ref}
          autoCapitalize="none"
          autoCorrect={false}
          keyboardType="email-address"
          style={[styles.input, style]}
          placeholder="user@example.com"
          {...rest}
        />
        {error ? <Text style={styles.error}>{error}</Text> : null}
      </View>
    );
  }
);

const styles = StyleSheet.create({
  container: {
    width: '100%',
    marginBottom: 16,
  },
  label: {
    fontSize: 14,
    color: '#222222',
    marginBottom: 8,
  },
  input: {
    height: 48,
    borderWidth: 1,
    borderColor: '#d0d0d0',
    borderRadius: 8,
    paddingHorizontal: 12,
    fontSize: 16,
    backgroundColor: '#ffffff',
  },
  error: {
    marginTop: 4,
    color: '#d32f2f',
    fontSize: 12,
  },
});

EmailField.displayName = 'EmailField';

