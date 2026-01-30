const NICKNAME_REGEX = /^[A-Za-z0-9_]+$/;
const NAME_REGEX = /^[A-Za-z][A-Za-z '\\-]*$/;
const EMAIL_REGEX = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

const MIN_NICKNAME_LEN = 3;
const MAX_NICKNAME_LEN = 20;
const MIN_PASSWORD_LEN = 6;
const MAX_PASSWORD_LEN = 72;
const MIN_AGE = 12;
const MAX_AGE = 100;
const MAX_NAME_LEN = 50;
const MAX_EMAIL_LEN = 254;

export function validateLoginFields({ identifier, password }) {
    const trimmedIdentifier = identifier.trim();

    if (!trimmedIdentifier) {
        return { error: "Identifier is required." };
    }

    if (trimmedIdentifier.includes('@')) {
        if (trimmedIdentifier.length > MAX_EMAIL_LEN || !EMAIL_REGEX.test(trimmedIdentifier)) {
            return { error: "Email format is invalid." };
        }
    } else {
        if (
            trimmedIdentifier.length < MIN_NICKNAME_LEN ||
            trimmedIdentifier.length > MAX_NICKNAME_LEN ||
            !NICKNAME_REGEX.test(trimmedIdentifier)
        ) {
            return { error: "Nickname must be 3-20 characters and contain only letters, numbers, or underscores." };
        }
    }

    if (!password) {
        return { error: "Password is required." };
    }
    if (password.length < MIN_PASSWORD_LEN || password.length > MAX_PASSWORD_LEN) {
        return { error: "Password must be 6-72 characters." };
    }

    return { error: "", values: { identifier: trimmedIdentifier, password } };
}

export function validateRegisterFields({
    nickname,
    age,
    gender,
    first_name,
    last_name,
    email,
    password,
    confirm_password
}) {
    const trimmedNickname = nickname.trim();
    const trimmedGender = gender.trim();
    const trimmedFirstName = first_name.trim();
    const trimmedLastName = last_name.trim();
    const trimmedEmail = email.trim();
    const parsedAge = Number(age);

    if (!trimmedNickname) {
        return { error: "Nickname is required." };
    }
    if (
        trimmedNickname.length < MIN_NICKNAME_LEN ||
        trimmedNickname.length > MAX_NICKNAME_LEN ||
        !NICKNAME_REGEX.test(trimmedNickname)
    ) {
        return { error: "Nickname must be 3-20 characters and contain only letters, numbers, or underscores." };
    }

    if (!Number.isInteger(parsedAge) || parsedAge < MIN_AGE || parsedAge > MAX_AGE) {
        return { error: "Age must be between 12 and 100." };
    }

    if (!trimmedGender) {
        return { error: "Gender is required." };
    }
    const normalizedGender = trimmedGender.toLowerCase();
    if (normalizedGender !== 'male' && normalizedGender !== 'female') {
        return { error: "Gender must be Male or Female." };
    }

    if (!trimmedFirstName) {
        return { error: "First name is required." };
    }
    if (trimmedFirstName.length > MAX_NAME_LEN || !NAME_REGEX.test(trimmedFirstName)) {
        return { error: "First name can only contain letters, spaces, apostrophes, or hyphens." };
    }

    if (!trimmedLastName) {
        return { error: "Last name is required." };
    }
    if (trimmedLastName.length > MAX_NAME_LEN || !NAME_REGEX.test(trimmedLastName)) {
        return { error: "Last name can only contain letters, spaces, apostrophes, or hyphens." };
    }

    if (!trimmedEmail) {
        return { error: "Email is required." };
    }
    if (trimmedEmail.length > MAX_EMAIL_LEN || !EMAIL_REGEX.test(trimmedEmail)) {
        return { error: "Email format is invalid." };
    }

    if (!password) {
        return { error: "Password is required." };
    }
    if (password.length < MIN_PASSWORD_LEN || password.length > MAX_PASSWORD_LEN) {
        return { error: "Password must be 6-72 characters." };
    }
    if (!confirm_password) {
        return { error: "Confirm password is required." };
    }
    if (password !== confirm_password) {
        return { error: "Passwords do not match." };
    }

    return {
        error: "",
        values: {
            nickname: trimmedNickname,
            age: parsedAge,
            gender: normalizedGender === 'male' ? 'Male' : 'Female',
            first_name: trimmedFirstName,
            last_name: trimmedLastName,
            email: trimmedEmail,
            password
        }
    };
}
