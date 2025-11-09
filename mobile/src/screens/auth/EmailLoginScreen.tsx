import { NativeStackScreenProps } from '@react-navigation/native-stack';
import { useCallback, useRef, useState } from 'react';
import { View, Button, StyleSheet, TextInput, Alert } from 'react-native';
import { z } from 'zod';
import type { RootStackParamList } from '../../navigation/AppNavigator';
import { EmailField } from '../../components/forms/EmailField';

type Props = NativeStackScreenProps<RootStackParamList, 'Login'>;

const emailSchema = z.string().email({ message: 'Invalid email address' });

export function EmailLoginScreen({ navigation }: Props) {
  const inputRef = useRef<TextInput>(null);
  const [email, setEmail] = useState('');
  const [error, setError] = useState<string | undefined>(undefined);

  const handleSubmit = useCallback(() => {
    const result = emailSchema.safeParse(email.trim());
    if (!result.success) {
      setError(result.error.issues[0]?.message);
      inputRef.current?.focus();
      return;
    }

    setError(undefined);
    // TODO: Integrate with auth API (magic link / OTP flow)
    Alert.alert('Login link sent', 'Check your email to continue.', [
      {
        text: 'Go to dashboard',
        onPress: () => navigation.replace('Home'),
      },
    ]);
  }, [email, navigation]);

  return (
    <View style={styles.container}>
      <EmailField
        ref={inputRef}
        value={email}
        onChangeText={setEmail}
        error={error}
        autoFocus
      />
      <Button title="Send magic link" onPress={handleSubmit} />
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    justifyContent: 'center',
    paddingHorizontal: 24,
    backgroundColor: '#ffffff',
  },
});

