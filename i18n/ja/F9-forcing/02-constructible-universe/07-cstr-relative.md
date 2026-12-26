---
title: セットの追加
---

$x$ を $\mathbf{L}$ にはない自然数のセットとする。 $x$ を含む内部モデルが必要で、それをできるだけ小さくしたいと考えています。そこで、再度 $\mathbf{L}$ の構築を行い、$x$ に参加させます。これを行うには 2 つの方法があります。最初の $x$ は、各式が尋ねる可能性のある質問です。「$n$ は $x$ の中にありますか?」 2 番目のオブジェクトでは、$x$ は最初から存在するオブジェクトです。一連の数値の場合、どちらの方法でも同じクラスが与えられます。他のセットでは異なる場合があります。

セット $A$ および $X$ の場合、$\operatorname{Def}_A(X)$ を、構造体 $(X, \in, A \cap X)$ のパラメーターで定義できる $X$ のサブセットのセットとします。式には関係記号がもう 1 つあり、$b \in A$ の場合は $b \in X$ に当てはまります。 $A = \emptyset$ の場合は、再び $\operatorname{Def}(X)$ になります。

::: definition def:cstr-relative (相対的な構築可能性)
$A$をセットとします。 **相対構成可能性**のクラス $\mathbf{L}[A]$ および $\mathbf{L}(A)$ は、極限順序数 $\lambda$ での結合を含む、これらのステージの結合です。
$$ \begin{aligned} L_0[A] &= \emptyset, & L_{\alpha + 1}[A] &= \operatorname{Def}_A(L_\alpha[A]), & L_\lambda[A] &= \bigcup_{\alpha < \lambda} L_\alpha[A] ; \\ L_0(A) &= \{A\} \cup \operatorname{TC}(A), & L_{\alpha + 1}(A) &= \operatorname{Def}(L_\alpha(A)), & L_\lambda(A) &= \bigcup_{\alpha < \lambda} L_\alpha(A) . \end{aligned} $$
:::

角括弧は $A$ が質問であることを意味し、丸括弧は $A$ が要素であることを意味します。開始 $L_0(A)$ は、$A$ を含む最小推移性セットです。 $A \in \mathbf{L}$ の場合、新しいものは何もなく、両方のクラスが $\mathbf{L}$ になります。

::: theorem thm:cstr-l-of-a (2 つのクラスのうち最小のものは何ですか)
$A$をセットとします。 ZF はスキーマとして次のことを証明します。

1. $\mathbf{L}[A]$ は内部モデル $A \cap \mathbf{L}[A] \in \mathbf{L}[A]$ であり、選択公理は $\mathbf{L}[A]$ に当てはまります。 $N$ が $A \cap N \in N$ の内部モデルの場合、$\mathbf{L}[A] \subseteq N$。
2. $\mathbf{L}(A)$はインナーモデル、$A \in \mathbf{L}(A)$です。 $N$ が $A \in N$ の内部モデルの場合、$\mathbf{L}(A) \subseteq N$。
:::

::: proof
*どちらのクラスも内部モデルです。* ステージは推移的であり、@prop:cstr-levels のように成長します。 $L_\alpha[A]$ の場合、同じ証明により、無限 $\alpha$ の $L_\alpha[A] \cap \mathbf{Ord} = \alpha$ および $|L_\alpha[A]| = |\alpha|$ も得られます。 $L_\alpha(A)$ では、ステージが推移的であるため、順序数は順序数 $o_\alpha$ を形成します。 $L_\alpha(A)$、つまり $o_\alpha \in L_{\alpha + 1}(A)$ および $o_{\alpha + 1} > o_\alpha$ 上で定義可能です。したがって、$\mathbf{L}(A)$ にはすべての順序数が含まれます。 $\theta = \mathbf{Ord}$ に対する @lem:cstr-reflection と @thm:cstr-zf の証明では、4 つの事実のみが使用されます。ステージは推移的なセットであり、ステージは成長し、制限は結合であり、新しいステージには前のステージの定義可能なサブセットが含まれます。したがって、これらの証明は両方のクラスにおける ZF の公理を与えます。

*セット $B = A \cap \mathbf{L}[A]$ は $\mathbf{L}[A]$ 内にあります。* $B$ はセット $A$ のサブセットです。置き換えにより、$\alpha$ と $B \subseteq L_\alpha[A]$ があります。それから$B = \{x \in L_\alpha[A] : x \in A\}$、そしてこのセットは$\operatorname{Def}_A(L_\alpha[A])$にあります。

*$C = A \cap N \in N$ の場合は $\mathbf{L}[A] \subseteq N$。* パラメーター $C \in N$ の場合、関数 $\alpha \mapsto L_\alpha[C]$ は $N$ に対して絶対です。証明は @prop:cstr-l-absolute の証明であり、真理の関係に原子式がもう 1 つあります。つまり、$\alpha$ ごとに $L_\alpha[C] \in N$ になります。ここで、$\alpha$ の帰納法による $L_\alpha[A] = L_\alpha[C]$: $X = L_\alpha[A] = L_\alpha[C]$ の場合、$X \subseteq N$、つまり $A \cap X = C \cap X$ となり、次のステージは等しくなります。ということで$\mathbf{L}[A] \subseteq N$。

*$\mathbf{L}[A]$ での選択。* $N = \mathbf{L}[A]$ と $C = B$ には最後のステップを使用します。これは、$\mathbf{L}[A] = \mathbf{L}[B]$ であり、「各セットは何らかの $L_\alpha[B]$ にある」という文が $\mathbf{L}[A]$ で真であることを示しています。 $\mathbf{L}[A]$ では、@cor:cstr-v-equals-l のパート 2 と同様に議論できるようになりました。各セットは、無限の $\alpha$ を持ついくつかの $L_\alpha[B]$ のサブセットであり、このセットには順序数への全単射があります。したがって、各セットには順序があります。

*$A \in N$ の場合は $\mathbf{L}(A) \subseteq N$。* $L_0(A)$ のセットは、@prop:absm-recursive-notions のパート 1 によって $N$ にあります。この開始からの再帰は、$N$ にとって絶対的です。したがって、すべてのステージは $N$ であり、$N$ は推移的です。
:::

クラス $\mathbf{L}[A]$ には $A$ を含める必要はありません。これには $A \cap \mathbf{L}[A]$ という部分のみが含まれており、式で求めることができるのはこれだけです。セット $x \subseteq \omega$ の場合、これは違いはありません。$\omega \subseteq \mathbf{L}[x]$、つまり $x \cap \mathbf{L}[x] = x$ です。

::: example ex:cstr-real (実数を 1 つ追加する)
$x \subseteq \omega$を$x \notin \mathbf{L}$にしましょう。 $\mathbf{L}[x]$ の最初のステージは、$n \le \omega$ の $L_n[x] = V_n$ です。セット $x$ は、式「$b \in x$」により、$L_{\omega + 1}[x]$ に含まれます。つまり、$\mathbf{L}[x]$ のステージ $\omega + 1$ には、$\mathbf{L}$ にはないセットがあります。これは ZFC のモデルであり、定理によれば、$x$ を含む最小の内部モデルです。

偶数の無限集合 $x$ と集合 $y = \{n : 2n \in x\}$ を追加すると、$\mathbf{L}[x] = \mathbf{L}[y]$ になります。 2 つのセットはそれぞれ、もう一方のセットから計算できるため、もう一方のセットのモデル内にあります。
:::

## 選択肢が失われる可能性がある場所

$\mathbf{L}(A)$ では選択の証明が機能しないのはなぜですか? $\mathbf{L}[A]$ では、各ステージに順順序数の順序型のリストがあり、そこから次のリストを取得します。 $\mathbf{L}(A)$ では、$\{A\} \cup \operatorname{TC}(A)$ セットから開始しますが、このセットのリストを提供する人は誰もいません。 $\mathbf{L}(A)$ で順序が正しい場合、すべてのステージのリストを取得し、$\mathbf{L}(A)$ で選択が true になります。何もない場合、選択は false になります。

最も重要なケースは $A = \mathbb{R}$ です。この文脈では、$\mathbb{R} = \mathcal{P}(\omega)$ を取り上げます。したがって、$\mathbf{L}(\mathbb{R})$ は、すべての実数を含む最小の内部モデルです。 $\mathbb{R}$ が $\mathbf{L}(\mathbb{R})$ で順序が正しい場合、選択は $\mathbf{L}(\mathbb{R})$ で真となります。 $\mathbf{V} = \mathbf{L}$ の場合はこれに該当し、次に $\mathbf{L}(\mathbb{R}) = \mathbf{L}$ になります。一般に、それは失敗する可能性があり、[@jech2003] はそのようなモデルを扱います。弱い原則は安全です。従属選択の公理が $\mathbf{V}$ で成立する場合、それは $\mathbf{L}(\mathbb{R})$ (@exr:cstr-dc) でも成立します。このため、$\mathbf{L}(\mathbb{R})$ は、実数セットの行儀の良い理論を使用した分析に適しています。第 11 章では、自然数を使った無限ゲームのそれぞれに、プレイヤーの 1 人が勝つための戦略がある世界を探します。

::: check chk:cstr-relative
1. $\mathbf{L}[\omega]$とは何ですか? $\mathbf{L}(\{\omega, 5\})$とは何ですか?
2. $x, y \subseteq \omega$ と $y \in \mathbf{L}[x]$ とします。 $\mathbf{L}[y] \subseteq \mathbf{L}[x]$ を表示します。
3. $\mathbf{L}[z]$ に 2 つの指定されたセット $x, y \subseteq \omega$ が含まれるようなセット $z \subseteq \omega$ を見つけます。
4. $\omega$ のすべてのサブセットを含む内部モデルはどれですか?一番小さいものに名前をつけてください。
:::
