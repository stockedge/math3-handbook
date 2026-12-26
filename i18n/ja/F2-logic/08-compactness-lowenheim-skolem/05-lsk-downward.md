---
title: 下向きのレーヴェンハイム・スコレムの定理
---

構造は大きいかもしれませんが、可算言語はそれについて可算多くのことしか言えません。このセクションでは、そのカウントを定理に変換します。可算言語の各構造には可算な基本部分構造があり、それに特定の可算セットが含まれるように求めることができます。第 7 章のヘンキン構造が定数を追加したように、証明は証人を追加することによって小さな構造を構築します。

## スコーレム関数

::: definition def:lsk-skolem-function (スコーレム関数)
$\mathfrak{B}$ を $\mathcal{L}$ 構造、$\varphi(x_1, \dots, x_n, y)$ を式とします。 $\mathfrak{B}$ の $\varphi$ の **Skolem 関数**は、すべての $b_1, \dots, b_n \in B$ に対して、$\mathfrak{B} \models \exists y \, \varphi[b_1, \dots, b_n]$ の場合は $\mathfrak{B} \models \varphi[b_1, \dots, b_n, f_{\varphi}(b_1, \dots, b_n)]$ となるような関数 $f_{\varphi} \colon B^n \to B$ です。
:::

::: lean def:lsk-skolem-function
:::

$n = 0$ の場合、Skolem 関数は $B$ の要素であり、文 $\exists y \, \varphi$ (存在する場合) の証人です。 Skolem 関数が存在します。$\vec{b}$ と $\mathfrak{B} \models \exists y \, \varphi[\vec{b}]$ の各タプルについて、証人のセットは空ではなく、その要素の 1 つを選択します。他のタプルについては、$B$ の任意の要素を選択します。一般に、証人を選択するルールはないため、このステップでは選択公理 (@rem:card-axiom-of-choice) が使用されます。一部の構造にはルールが存在します。 $\mathfrak{N}$ では最小限の証人を取ることができ、@ex:lsk-q-in-r ではルールに従って合理的な証人が証明されました。

## 定理

::: theorem thm:lsk-downward (下向きのレーベンハイム・スコレムの定理)
$\mathcal{L}$ を可算言語、$\mathfrak{B}$ を $\mathcal{L}$ 構造、$X \subseteq B$ を可算セットとします。この場合、$\mathfrak{B}$ には、$X \subseteq A$ を持つ可算基本部分構造 $\mathfrak{A}$ があります。
:::

これは、下向きの形式の **レーベンハイム-スコレムの定理**、または下向きのレーベンハイム-スコレムの定理です。

::: proof
$\mathcal{L}$ の式は、可算な記号セットにわたる有限の文字列であるため、@lem:henk-formulas-countable のように、数えられるほど多くの数式が存在します。各式 $\varphi(x_1, \dots, x_n, y)$ に対して、$\mathfrak{B}$ のスコーレム関数 $f_{\varphi}$ を選択します。最初のステージが空にならないように、要素 $b_0 \in B$ を選択します。セット $A_0 \subseteq A_1 \subseteq A_2 \subseteq \dots$ を定義します。
$$ A_0 = X \cup \{ b_0 \}, \qquad A_{k + 1} = A_k \cup \{ f_{\varphi}(a_1, \dots, a_n) : \varphi \text{ a formula}, \ a_1, \dots, a_n \in A_k \} , $$
そして$A = \bigcup_{k} A_k$にしましょう。 @fig:lsk-skolem-hull はステージを示します。

各 $A_k$ は、$k$ の帰納法により数えられます。セット $A_0$ は可算です。 $A_k$ が可算である場合、各セット $A_k^n$ は可算 (@prop:card-product-countable) であり、$A_k^n$ の式とタプルのペアは可算セットを形成します。したがって、$A_{k + 1}$ は、可算セットの可算多くの画像の結合です。 @prop:card-countable-union、@cor:card-image-countableで数えられます。すると、$A$ は @prop:card-countable-union で数えられます。これらの手順では、@rem:card-countable-choice で説明されているように、可算選択を使用する可算セットのリストを選択します。

次に、$A$ は $\mathfrak{B}$ の部分構造のユニバースです。 $f$ を $n$ 項関数シンボル、$a_1, \dots, a_n \in A$ とする。ステージが増えるため、$a_i$ はすべて 1 つのステージ $A_k$ に収まります。式 $f(x_1, \dots, x_n) = y$ には $f^{\mathfrak{B}}(a_1, \dots, a_n)$ という証人が 1 つだけあるため、Skolem 関数によってそれが得られ、それは $A_{k + 1}$ にあります。同様に、式 $c = y$ は $c^{\mathfrak{B}}$ を $A_1$ に代入します。したがって、$A$ には定数が含まれており、$\mathfrak{B}$ の関数の下で閉じられており、$A$ は空ではありません。 $\mathfrak{A}$ を、ユニバース $A$ を持つ $\mathfrak{B}$ の部分構造とします。

最後に、Tarski-Vaught テスト (@thm:lsk-tarski-vaught) を適用します。 $a_1, \dots, a_n \in A$ と $\mathfrak{B} \models \exists y \, \varphi[a_1, \dots, a_n]$ とします。すべての $a_i$ は 1 つのステージ $A_k$ に存在するため、$b = f_{\varphi}(a_1, \dots, a_n)$ は $A_{k + 1} \subseteq A$ および $\mathfrak{B} \models \varphi[a_1, \dots, a_n, b]$ に存在します。つまり、$\mathfrak{A} \preccurlyeq \mathfrak{B}$、そして$X \subseteq A_0 \subseteq A$です。
:::

::: lean thm:lsk-downward
:::

::: figure fig:lsk-skolem-hull {fig=f2-lsk-skolem-hull width=0.9}
大宇宙$B$内の@thm:lsk-downwardの証明の段階。ステージ $A_0$ は、指定された可算セットを保持します。各矢印は、1 つのステージの要素における Skolem 関数の値であり、次のステージに到達します。ステージの和集合 $A$ は可算であり、タルスキー-ヴォート テストに合格します。
:::

同じ証明は、どのようなサイズの言語でも機能します。この場合、$A_0$ のサイズは $X$ 以下で、各ステージでは、式と有限タプルの各ペアに最大 1 つの要素が追加されます。 F3 集合論が証明する無限基数の算術がこの限界を与えます。

::: remark rem:lsk-downward-general (一般的な境界)
$\mathfrak{B}$ を $\mathcal{L}$ 構造とし、$X \subseteq B$ とします。次に、$\mathfrak{B}$ は、$X \subseteq A$ を含む基本部分構造 $\mathfrak{A}$ を持ち、$A$ が、$X$、$\mathbb{N}$ および $\mathcal{L}$ の式のセットの最大のものより大きくなりません。無限の $X$ と $X$ 以下の言語の場合、$|A| = |X|$ が得られます。
:::

## 実際のフィールドの可算部分

::: example ex:lsk-countable-reals (実数の可算基本部分構造)
$\mathfrak{R} = (\mathbb{R}, 0, 1, +, -, \cdot, <)$ にしましょう。 @thm:lsk-downwardと$X = \emptyset$により、可算の$\mathfrak{A} \preccurlyeq \mathfrak{R}$が存在します。したがって、$\mathfrak{A}$ は、各正の要素が平方根を持ち、奇数次の各多項式が根を持つ順序付けされたフィールドです。フィールド $\mathfrak{A}$ には、$1$ が含まれており、$+$、$-$、およびその逆の下で文 $\forall x \, (\neg x = 0 \to \exists y \, x \cdot y = 1)$ によって閉じられているため、$\mathbb{Q}$ が含まれています。

最小上限プロパティは $\mathfrak{A}$ で失敗します。 $A$ は可算ですが、$\mathbb{R}$ は不可 (@ex:card-reals-uncountable) なので、実際の $r \notin A$ が存在します。 $S = \{ a \in A : a < r \}$にしましょう。これには、$r$ より下の有理数が含まれており、$r$ より上の各有理数は、$A$ の $S$ の上限です。 $s \in A$ が $A$ の $S$ の最小上限であるとします。次に$s \neq r$。 $s < r$ の場合、$s < q < r$ をもつ有理 $q$ は $S$ 内にあり、$s$ より大きくなります。 $s > r$ の場合、$r < q < s$ を伴う有理 $q$ はより小さい上限になります。どちらも false であるため、$S$ には $A$ の最小上限がありません。
:::

この例は、最小上限プロパティがこの言語の一次文のセットによって表現されないことを示しています。それは宇宙のすべての部分集合について語り、一次公式は要素についてのみ定量化します。 @sec:lsk-limits はこの点に戻ります。

## スコーレムのパラドックス

F3 集合論で述べられているように、$T$ を言語 $\{ \in \}$ の集合論の公理とし、$T$ が矛盾しないと仮定します。 @thm:henk-model-existence により、$T$ はモデルを持ち、@thm:lsk-downward により、可算モデル $\mathfrak{M}$ を持ちます。集合論では、$\mathbb{N}$ のすべての部分集合の集合が数えられないことを証明します。したがって、$\mathfrak{M}$ には、「$x$ は不可算である」という式を満たす要素 $m$ があり、$m$ には、$M$ と $e \in^{\mathfrak{M}} m$ の可算数の要素 $e$ しかありません。これは*スコレムのパラドックス*です。

それは矛盾ではありません。 「$x$ は不可算である」という公式は、$M$ のどの要素も $\mathfrak{M}$ の自然数から $x$ のメンバーへの全単射ではないことを示しています。全単射は $\mathfrak{M}$ の外側に存在しますが、$M$ の要素ではありません。したがって、$\mathfrak{M}$ の「可算」と「不可算」という単語は、$\mathfrak{M}$ に含まれる関数を指しており、これらはすべての関数よりも少ない場合があります。

::: check chk:lsk-downward
1. @thm:lsk-downward の証明で、なぜ $a_1, \dots, a_n \in A$ のすべてが 1 つの段階 $A_k$ にあるのでしょうか?
2. $\mathfrak{B} = (\mathbb{R}, <)$ と $X = \{ \sqrt{2} \}$ とします。 $X$ を含む $\mathfrak{B}$ の可算基本部分構造を記述します。 @ex:lsk-q-in-rを使用してください。
3. $(\mathbb{N}, <)$ のすべての基本部分構造を検索します。式 $\forall z \, \neg (z < y)$ および $x < y \wedge \forall z \, \neg (x < z \wedge z < y)$ に対して Tarski-Vaught 検定を使用します。
:::
