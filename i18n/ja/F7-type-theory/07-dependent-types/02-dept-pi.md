---
title: 「Π型」
---

依存型の場合、型に変数を含めることができるため、$\Gamma \vdash t : A$ (@def:stlc-typing) 以外に、$\Gamma \vdash A : \mathrm{Type}$ の判定では、$A$ がコンテキスト $\Gamma$ 内の型であると判断されます。コンテキスト $x_1 : A_1, \dots, x_n : A_n$ は各変数を 1 回宣言し、各 $A_i$ はその前のコンテキスト内の型であるため、$A_i$ には $x_1, \dots, x_{i-1}$ を含めることができます。

::: definition def:dept-pi (Π型)
$\Gamma \vdash A : \mathrm{Type}$ とし、$B$ をコンテキスト $\Gamma, x : A$ のタイプとします。 **Π型** $\Pi x{:}A.B$ は、各 $a : A$ を $B[x := a]$ の項に送信する関数の型です。その形成、導入、除去のルールは次のとおりです。
$$ \begin{gathered} \dfrac{\Gamma \vdash A : \mathrm{Type} \quad \Gamma, x : A \vdash B : \mathrm{Type}}{\Gamma \vdash \Pi x{:}A.B : \mathrm{Type}}\ \Pi\mathrm{F} \qquad \dfrac{\Gamma, x : A \vdash b : B}{\Gamma \vdash \lambda x{:}A.b : \Pi x{:}A.B}\ \Pi\mathrm{I} \\[8pt] \dfrac{\Gamma \vdash f : \Pi x{:}A.B \quad \Gamma \vdash a : A}{\Gamma \vdash f\,a : B[x := a]}\ \Pi\mathrm{E} \end{gathered} $$
その計算規則は β 規則 $(\lambda x{:}A.b)\,a \to_\beta b[x := a]$ です。変数 $x$ は、$B$ と $b$ にバインドされています。
:::

::: lean def:dept-pi
:::

@fig:dept-pi は 4 つのルールを並べて示します。 $\Pi\mathrm{E}$ では、$f\,a$ の型は、その型だけでなく、引数 $a$ にも依存します。 $\mathrm{cons}$ と引数 $\mathrm{succ}\,\mathrm{zero}$ の場合、次のようになります。
$$ \mathrm{cons}\,(\mathrm{succ}\,\mathrm{zero}) : \mathrm{Nat} \to \mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero}) \to \mathrm{Vec}\,(\mathrm{succ}\,(\mathrm{succ}\,\mathrm{zero})). $$

::: figure fig:dept-pi {fig=f7-dept-pi width=1.0}
Π型の形成、導入、除去、計算のルール。以下のストリップは、$B$ で $x$ が自由でない場合を示しています。Π 型は矢印であり、単純に型付けされた微積分の規則が適用されます。
:::

コンテキストの順序は重要です。$n : \mathrm{Nat}, v : \mathrm{Vec}\,n$ では、宣言の場所を変更することはできません。 @sec:dept-cube が変換規則を示すまで、計算までに等しい型は同じ型としてカウントされます。

::: proposition prop:dept-arrow (矢はΠ型です)
$x$を$B$の中で自由でない変数とし、$\Pi x{:}A.B$には$A \to B$を書きます。この場合、$A \to B$ のルール $\Pi\mathrm{F}$、$\Pi\mathrm{I}$、および $\Pi\mathrm{E}$ は関数型のルールであり、単純型計算のルール $\to\mathrm{I}$ と $\to\mathrm{E}$ はそのインスタンスです。
:::

::: proof
$B$ では $x$ が空いていないため、置換 $B[x := a]$ は $B$ になります。したがって、$\Pi\mathrm{E}$ は、$f : A \to B$ と $a : A$ から $f\,a : B$ を推論し、つまり $\to\mathrm{E}$ となります。ルール $\Pi\mathrm{I}$ は、$\Gamma, x : A \vdash b : B$ から $\lambda x{:}A.b : A \to B$、つまり $\to\mathrm{I}$ を推測します。 $\Pi\mathrm{F}$ では、タイプ $B$ は $x$ を使用しないため、前提条件 $\Gamma, x : A \vdash B : \mathrm{Type}$ は、$\Gamma \vdash B : \mathrm{Type}$ が使用する場合に正確に当てはまります。これは、弱化と強化、未使用の宣言の削除を使用します。これらは、この章 [@barendregt1992] のすべてのシステムに当てはまります。
:::

::: lean prop:dept-arrow
:::

Leanでは、`(x : A) → B x` は $\Pi x{:}A.B$ であり、`∀ n : Nat, P n` は `(n : Nat) → P n` (@sec:typ-dependent) と同じ用語です。

```lean
example : (∀ n : Nat, n + 0 = n) = ((n : Nat) → n + 0 = n) := rfl
example (P : Nat → Prop) (h : ∀ n, P n) : P 3 := h 3
```

したがって、型としての命題 (@def:typ-propositions-as-types) では、普遍量化子は `Prop` への Π 型になります。

::: proposition prop:dept-forall-rules (∀のルールはΠのルールです)
$A$ を型とし、$P$ を $A$ 上の命題の族とし、したがって $\Gamma, x : A \vdash P\,x : \mathrm{Prop}$ とします。 $\forall x{:}A.\,P\,x$ を $\Pi x{:}A.\,P\,x$ と読み、証明を命題の用語として読みます。この場合、@def:fnd-forall-rules のルール ${\forall}\mathrm{E}$ は $\Pi\mathrm{E}$ となり、ルール ${\forall}\mathrm{I}$ とその固有変数条件 (@def:fnd-eigenvariable) は $\Pi\mathrm{I}$ となります。
:::

::: proof
$f : \Pi x{:}A.\,P\,x$ および $a : A$ の場合、ルール $\Pi\mathrm{E}$ により $f\,a : P\,a$、つまり ${\forall}\mathrm{E}$ が与えられます。置換によりキャプチャ (@sec:ulc-substitution) が回避されるため、用語は常に置換可能です。

${\forall}\mathrm{I}$ の場合、$b$ をコンテキスト $\Gamma, x : A$ における $P\,x$ の証明とします。その開いた仮定は、$\Gamma$ 内の証明変数 $h : C$ であり、$x$ はすべての $\Gamma$ の後に来るため、$x$ はどの $C$ でも自由ではありません。これが固有変数条件です。次に、$\Pi\mathrm{I}$ は $\lambda x{:}A.b : \Pi x{:}A.\,P\,x$ を与えます。逆に、オープン仮定 $h : C$ で $x$ がフリーの場合、$x$ は $h$ の前に宣言され、$\Pi\mathrm{I}$ はコンテキストの最後の変数のみをバインドします。したがって、固有変数の条件が要求するように、ルールは $x$ をバインドできません。
:::

::: lean prop:dept-forall-rules
:::

::: check chk:dept-pi
1. $\Pi\mathrm{E}$ を使用するたびに、$\mathrm{cons}\,\mathrm{zero}\,\mathrm{zero}\,\mathrm{nil}$ のタイプを指定します。
2. $\Pi n{:}\mathrm{Nat}.\,\mathrm{Vec}\,n \to \mathrm{Nat}$はアロータイプですか？
3. コンテキスト $v : \mathrm{Vec}\,n, n : \mathrm{Nat}$ が発生しないのはなぜですか?
:::
