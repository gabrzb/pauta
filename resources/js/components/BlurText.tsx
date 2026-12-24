import { motion, MotionConfig } from 'motion/react';

export default function BlurText({ text }: { text: string }) {
    return (
        <MotionConfig reducedMotion="user">
            <span className="flex flex-wrap">
                <span className="sr-only select-none">{text}</span>
                {text.split(' ').map((word, i, words) => {
                    const delay = i * 0.06;
                    return (
                        <motion.span
                            key={i}
                            aria-hidden="true"
                            className="inline-block will-change-[transform,filter,opacity]"
                            initial={{ filter: 'blur(10px)', opacity: 0, y: -50 }}
                            animate={{ filter: 'blur(0px)', opacity: 1, y: 0 }}
                            transition={{
                                duration: 0.7,
                                ease: 'linear',
                                delay,
                                y: { type: 'spring', visualDuration: 0.35, bounce: 0.35, delay },
                            }}
                        >
                            {word}
                            {i < words.length - 1 && '\u00A0'}
                        </motion.span>
                    );
                })}
            </span>
        </MotionConfig>
    );
}
