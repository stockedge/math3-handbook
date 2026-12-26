---
title: ω₁ のサブセットを持つ L
---

$A$ を $\mathbf{L}$ に 1 つのセットを追加すると、連続体仮説は存続しますか? $A$ が $\aleph_2$ 多くの実数をコーディングする場合、その必要はありません。したがって、$A$ を小さいもの、つまり $\omega_1$ のサブセットとします。クラス $\mathbf{L}[A]$ は、ZFC (@def:cstr-relative および @thm:cstr-l-of-a) のモデルです。どのような力を持っているのでしょうか？

枢機卿 $\kappa \ge \omega_1$ については、$A \subseteq \kappa$ がその場所に留まるため、古い証明が機能します。ハードケースは$\kappa = \omega$です。可算サブモデルには、$\omega_1$ のすべてを含めることはできません。したがって、崩壊によって $A$ が切断され、$L_\beta[A]$ ではなく $L_\beta[A \cap \alpha]$ で終了します。解決方法は、すべてのペア $(\alpha, \beta)$ を数えることです。

## パラメータによる縮合

$\sigma(z)$ を 1 つの自由変数 $z$ を持つ次の式とする。これは、累乗集合公理を持たない ZF の公理の有限リストと、「各集合は、ある順序数 $\alpha$ に対して $L_\alpha[z]$ にある」という結合です。リストは @eq:cstr-sigma の $\sigma$ 用に選択され、今度は関数 $\alpha \mapsto L_\alpha[z]$ 用に選択されます。この関数は、@thm:cstr-l-of-a の証明により、$z$ を含む推移的クラスに対して絶対的です。したがって、セクション 2.6 の証明から 2 つの事実が得られます。

1. $M$ が推移集合、$z \in M$、および $\sigma(z)$ が $M$ で true の場合、極限順序 $\delta = M \cap \mathbf{Ord}$ は $M = L_\delta[z]$ になります。
2. 順序数のセット $A$ に対して $\mathbf{V} = \mathbf{L}[A]$ の場合、各順序数 $\alpha$ には、$\sigma(A)$ が $L_\delta[A]$ で true となるような、$A \in L_\delta[A]$ を持つ制限順序数 $\delta > \alpha$ が存在します。これは、ステージ $L_\alpha[A]$ の @lem:cstr-reflection の反映です。

::: theorem thm:gchl-l-of-a ($\omega_1$ のサブセットを含む GCH)
$A \subseteq \omega_1$ と $\mathbf{V} = \mathbf{L}[A]$ とします。次に、無限基数 $\kappa$ ごとに $2^\kappa = \kappa^+$ になります。
:::

::: proof
選択の公理は true (@thm:cstr-l-of-a) です。

*$\kappa \ge \omega_1$の場合。* $B \subseteq \kappa$としましょう。 $\delta > \kappa$ を $A, B \in L_\delta[A]$ および $L_\delta[A]$ の $\sigma(A)$ と組み合わせます。 @rem:lsk-downward-general とは、$\kappa \cup \{A, B\} \subseteq X$ と $|X| = \kappa$ を備えた $X \preccurlyeq L_\delta[A]$ があります。 $\pi : X \to M$を崩壊とする。 $A$ と $B$ は $\kappa \subseteq X$ のサブセットであるため、$\pi(A) = A$ と $\pi(B) = B$ があります。つまり、$\sigma(A)$ は $M$ で真であり、事実 1 により $M = L_\beta[A]$ になります。やはり $|\beta| = |M| = \kappa$ なので、$B \in L_{\kappa^+}[A]$ になります。このセットのサイズは$\kappa^+$ですので、$2^\kappa \le \kappa^+$となります。

*$\kappa = \omega$の場合。* $x \subseteq \omega$としましょう。可算順序数 $\gamma > 0$ ごとに、$\omega$ から $\gamma$ への関数があります。 $\gamma$ ごとに 1 つ選択します。これらの関数はセットを形成するため、すべての構築順序の上に順序数が存在します。事実 2 により、$L_\delta[A]$ に $x$、$A$、およびこれらすべての関数が含まれ、$L_\delta[A]$ で $\sigma(A)$ が真となるような $\delta > \omega_1$ が存在します。 $X \preccurlyeq L_\delta[A]$ を $x, A \in X$ で数えられるようにします。

@ex:gchl-collapse-omega-two、$\omega \subseteq X$、および各可算順序数 $\gamma \in X$ は $X$ のサブセットです。$\omega$ から $\gamma$ への一部の関数は $X$ にあります。したがって、$X \cap \omega_1$ は可算順序数 $\alpha$ です。 $\pi : X \to M$を崩壊とします。それから
$$ \pi(x) = x, \qquad \pi(A) = \{\pi(\gamma) : \gamma \in A \cap X\} = A \cap \alpha . $$
したがって、文 $\sigma(A \cap \alpha)$ は $M$ で true となり、事実 1 により、可算 $\beta$ に対して $M = L_\beta[A \cap \alpha]$ が得られます。これは示しています
$$ \mathcal{P}(\omega) \subseteq \bigcup_{\alpha, \beta < \omega_1} L_\beta[A \cap \alpha] . $$ {#eq:gchl-ペア}
$\aleph_1 \cdot \aleph_1 = \aleph_1$ のペア $(\alpha, \beta)$ (@thm:crd-hessenberg) があり、右側の各セットは可算です。したがって、ユニオンには最大で $\aleph_1$ 要素 (@thm:crd-union-bound) と $2^{\aleph_0} = \aleph_1$ が含まれます。
:::

より大きなセット $A$ はどうですか? $A \subseteq \omega_2$ の場合、証明により $\kappa \ge \omega_2$ に対して $2^\kappa = \kappa^+$ が得られます。 $\kappa = \omega$ の場合、ペアには可算順序数のサブセット、折りたたみ下の $A$ のイメージが含まれるようになり、それらが多すぎる可能性があります。実際、CH はセット $A \subseteq \omega_2$ の $\mathbf{L}[A]$ で失敗する可能性があります。$\mathfrak{c} = \aleph_2$ を備えた ZFC の各モデルには、$\aleph_2$ 実数をリストするセット $A$ があります。

## L[a]のω₁

ここで、$a$ を実数とします。これは $\omega$ のサブセットであり、$\omega_1$ のサブセットでもあります。 $\mathbf{L}[a]$ 内に適用される定理により、モデル $\mathbf{L}[a]$ は GCH を満たします。その最初の不可算順序数を私たちのものと比較します。

$\omega$ から順序数への $\mathbf{L}[a]$ の関数は、$\mathbf{V}$ の関数でもあります。つまり、$\omega_1^{\mathbf{L}[a]} \le \omega_1$、@ex:cstr-cardinalsの$\mathbf{L}$については。 $a$ がより多くのことを知っている場合、$\mathbf{L}[a]$ にはより多くの機能があり、通常の $\omega_1^{\mathbf{L}[a]}$ は成長するだけです。

::: example ex:gchl-omega-one-la (序数を可算にする実数)
$\gamma$ を可算無限順序数とします。 $\omega$ から $\gamma$ への全単射 $f$ を選択し、
$$ a = \{2^m 3^n : f(m) < f(n)\} . $$
$\mathbf{L}[a]$ では、$\omega$ 上の関係 $\{(m, n) : 2^m 3^n \in a\}$ が見つかります。 $\gamma$タイプの取寄せ品です。整次数の型は絶対的なので、$\mathbf{L}[a]$ にはこの次数から $\gamma$ までの同型写像が含まれます。したがって、$\gamma$ は $\mathbf{L}[a]$ および $\gamma < \omega_1^{\mathbf{L}[a]}$ で数えられます。

可算順順序数ごとに、この種の実数が存在します。すべての可算順序数に対して同時に機能する実際の $a$ は *1 つありますか?続いて$\omega_1^{\mathbf{L}[a]} = \omega_1$。 $\mathbf{V} = \mathbf{L}$ では、それぞれの実体が機能します (例: $a = \emptyset$)。アクセスできない基数を含む ZFC が一貫している場合、ZFC はそのような実数が存在することを証明しません。
:::

実際の代わりに $\omega_1$ のサブセットを使用すると、常に可能です。 $\omega$ から各可算 $\gamma > 0$ への関数 $f_\gamma$ を選択し、$\mathbf{L}$ にある $\omega_1^3$ と $\omega_1$ の間の 1 つの全単射によって、$A \subseteq \omega_1$ にすべてのトリプル $(\gamma, n, f_\gamma(n))$ をコード化させます。次に、$\mathbf{L}[A]$ は GCH のモデルで、$\omega_1^{\mathbf{L}[A]} = \omega_1$ です。

実際に機能しない場合は、驚くべき結果が続きます。$\omega_1$ は、各 $\mathbf{L}[a]$ でアクセスできない基数です。 @exr:gchl-omega-one-inaccessible はそれを証明しており、証明には $\mathbf{L}[a]$ で GCH が使用されます。したがって、可算順序数と実数に関するステートメントは、少なくともアクセスできない基数と同等の強度を持っています。セクション 10.7 では可測基数以下で同じ状況が見つかり、セクション 11.6 では $\mathbf{L}$ の実数を再度調べます。

::: check chk:gchl-relative
1. $\kappa = \omega$ が $A$ が $\omega_2$ のサブセットではなく、$\omega_1$ のサブセットであるというケースの証明はどこにありますか?
2. 実際の $a$ の場合は、@eq:gchl-pairs を簡略化します。 $\mathbf{L}[a]$ のどのステージにすべての実数が含まれていますか?
3. $\omega_1^{\mathbf{L}[a]}$ は常に $\mathbf{V}$ の枢機卿ですか?
4. $a$ と $b$ を $b \in \mathbf{L}[a]$ の実数とします。 $\omega_1^{\mathbf{L}[a]}$ と $\omega_1^{\mathbf{L}[b]}$ を比較してください。
:::
