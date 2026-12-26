---
title: タルスキーの定理
---

第 5 章では、式 (@def:fol-satisfaction) の再帰によって構造内の真理を定義しました。その定義はメタ言語で書かれています。言語 $\mathcal{L}_A$ 自体は、ゲーデル数を通じて $\mathfrak{N}$ の真理を定義できますか?しましょう
$$ \mathrm{Tr} = \{ \ulcorner \sigma \urcorner : \sigma \text{ is a sentence of } \mathcal{L}_A \text{ and } \mathfrak{N} \models \sigma \} . $$
問題は、$\mathrm{Tr}$ が $\mathfrak{N}$ (@def:dfn-definable) の定義可能なセットであるかどうかです。

::: theorem thm:inc-tarski (タルスキーの定理)
セット $\mathrm{Tr}$ は $\mathfrak{N}$ では定義できません。$n$ ごとに、$n \in \mathrm{Tr}$ の場合にのみ $\mathfrak{N} \models \mathrm{True}[n]$ となるような $\mathcal{L}_A$ の式 $\mathrm{True}(y)$ はありません。
:::

::: proof
$\mathrm{True}(y)$ が $\mathrm{Tr}$ を定義するとします。対角補題 (@thm:inc-diagonal) を $\neg \mathrm{True}(y)$ に適用します。 $\lambda$という文が得られます。
$$ \mathsf{Q} \vdash \lambda \leftrightarrow \neg \mathrm{True}(\overline{\ulcorner \lambda \urcorner}) . $$
$\mathsf{Q}$ の各公理は $\mathfrak{N}$ で真であるため、健全性 (@thm:fnd-soundness) により、二条件は $\mathfrak{N}$ で真となります。 $\mathfrak{N}$ 内の数値 $\overline{\ulcorner \lambda \urcorner}$ の値は $\ulcorner \lambda \urcorner$ です。それで
$$ \mathfrak{N} \models \lambda \iff \mathfrak{N} \not\models \mathrm{True}[\ulcorner \lambda \urcorner] \iff \ulcorner \lambda \urcorner \notin \mathrm{Tr} \iff \mathfrak{N} \not\models \lambda , $$
ここで、2 番目のステップでは $\mathrm{True}$ が $\mathrm{Tr}$ を定義することを使用し、3 番目のステップでは $\mathrm{Tr}$ の定義を使用します。これは矛盾です。
:::

$\lambda$ という文は「私は真実ではありません」と言っています。それは、ゲーデル数 (@fig:inc-tarski) で正確に表現された、「この文は偽である」という嘘つきのパラドックスです。自然言語では、この逆説は、「真実」という言葉を不注意に使用できないことを示しています。算術では引数は証明であり、式 $\mathrm{True}$ が存在しないことを示します。この結果は **真実の定義不可能性** と呼ばれます。

::: figure fig:inc-tarski {fig=f2-inc-tarski width=0.95}
嘘つきの文。対角補題を $\neg \mathrm{True}(y)$ に適用すると、$\neg \mathrm{True}(\overline{\ulcorner \lambda \urcorner})$ と同等の文 $\lambda$ が得られます。 $\lambda$ が true の場合、その番号は $\mathrm{Tr}$ にないため、$\lambda$ は false になります。 $\lambda$ が false の場合、その番号は $\mathrm{Tr}$ にあるため、$\lambda$ は true になります。したがって、$\mathrm{True}$ が $\mathrm{Tr}$ を定義する式はありません。
:::

証明では、対角補題と $\mathfrak{N}$ の $\mathsf{Q}$ の健全性のみを使用します。したがって、固定点が存在する各構造に対して機能します。言語の真実は、メタ言語が @def:fol-satisfaction で行うように、より強力な言語で定義できますが、言語自体では定義できません。

タルスキーの定理はすでに不完全性の形を与えています。 $\mathsf{Q}$ で表される各セットは、同じ式によって $\mathfrak{N}$ で定義されます。したがって、$\mathrm{Tr}$ は表現できず、@prop:inc-representability によってそれを決定するプログラムはありません。 $T$ を、公理が $\mathfrak{N}$ で真となる決定可能な公理セットを持つ理論とする。 $T$ が証明する文のゲーデル数の集合は、@sec:inc-statements の式 $\mathrm{Prf}_T$ から構築された式によって、$\mathfrak{N}$ で定義可能です。健全性上、$\mathrm{Tr}$に含まれており、$\mathrm{Tr}$と同等ではありません。したがって、一部の真の文は $T$ の定理ではありません。 @sec:inc-statements はそのような文を見つけ、$\mathfrak{N}$ で $T$ が真であるという仮定を削除します。

::: check chk:inc-tarski
1. @thm:inc-tarski が $\mathsf{Q}$ のモデルであるという証明はどこで使用されますか?
2. 真の有界文のゲーデル数の集合は、@alg:pa-delta-zero によって決定可能です。これが @thm:inc-tarski と矛盾しないのはなぜですか?
3. $X$ を、$\mathfrak{N}$ で偽となる文のゲーデル数の集合とする。 $X$ は $\mathfrak{N}$ で定義できますか?
:::
