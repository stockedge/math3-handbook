---
title: 演習
---

::: exercise exr:fun-which-functions {level=1}
各ルールが最初のセットから 2 番目のセットまでの関数であるかどうかを決定します。そうでない場合は、@def:function のどの条件が失敗するかを述べます。

1. $x \mapsto x^2 - 1$から$\mathbb{Z}$へ。
2. $x \mapsto \lvert x \rvert$から$\mathbb{Z}$へ。
3. $x \mapsto \tfrac{1}{x^2 - 4}$から$\mathbb{R}$へ。
4. 人は、すべての人の集合から自分自身へ、自分の兄弟にマッピングされます。
5. セット $S$ は、$\{1, 2, 3\}$ から $\{1, 2, 3\}$ までの空でないサブセットのセットから、その最小要素にマップされます。
6. $\{(1, a), (2, b), (3, a)\}$を$\{1, 2, 3, 4\}$から$\{a, b\}$までのグラフとして設定します。
:::

::: exercise exr:fun-image-preimage-compute {level=1}
1. $f \colon \{1, 2, 3, 4, 5\} \to \{p, q, r, s\}$ を $f(1) = q$、$f(2) = s$、$f(3) = q$、$f(4) = p$、$f(5) = s$ とします。 $f(\{1, 3\})$、$f(\{1, 2, 3\})$、$f$、$f^{-1}(\{q\})$、$f^{-1}(\{r\})$、および $f^{-1}(\{p, s\})$ の範囲を検索します。
2. $g \colon \mathbb{R} \to \mathbb{R}$、$g(x) = x^2 - 2x$とします。 $g([0, 3])$、$g^{-1}(\{3\})$、$g^{-1}([-1, 0])$、$g^{-1}((-\infty, -2))$ を見つけます。
3. $h \colon \mathbb{Z} \to \mathbb{Z}$、$h(n) = n^2$とします。 $h(\{-2, -1, 0, 1, 2\})$ と $h^{-1}(\{0, 1, 2, 3, 4\})$ を見つけます。
:::

::: exercise exr:fun-compose-compute {level=1}
1. $f(x) = x^2 + 1$ と $g(x) = 3x - 2$ を $\mathbb{R}$ にします。 $g \circ f$、$f \circ g$、$f \circ f$、$g \circ g$ の式と、$x = 2$ でのそれぞれの値を見つけます。
2. $u \colon \{1, 2, 3\} \to \{1, 2, 3\}$ を $u(1) = 2$、$u(2) = 3$、$u(3) = 1$ とします。 $u \circ u$ と $u \circ u \circ u$ を見つけます。
3. $F(x) = \tfrac{1}{(x - 1)^2 + 4}$ を $\mathbb{R}$ の 3 つの単純な関数の複合として記述します。
:::

::: exercise exr:fun-decide-injective {level=1}
各関数が単射的であるかどうか、および全射的であるかどうかを決定します。それぞれの場合に証明または反例を示してください。

1. $f \colon \mathbb{R} \to \mathbb{R}$、$f(x) = 5 - 4x$。
2. $g \colon \mathbb{Z} \to \mathbb{Z}$、$g(n) = n + 7$。
3. $h \colon \mathbb{N} \to \mathbb{N}$、$h(n) = 3n$。
4. $k \colon \mathbb{R} \to \mathbb{R}$、$k(x) = x^2 + 4x$。
5. $m \colon \mathbb{R} \to [0, 1)$、$m(x) = x - \lfloor x \rfloor$。ここで、$\lfloor x \rfloor$ は最大 $x$ までの最大の整数です。
6. $s \colon \mathbb{Z} \times \mathbb{Z} \to \mathbb{Z}$、$s(a, b) = a + b$。
:::

::: exercise exr:fun-count-maps {level=1}
$A = \{1, 2, 3\}$ と $B = \{a, b\}$ とします。

1. $A$ から $B$ までのすべての関数を値のリスト $(f(1), f(2), f(3))$ としてリストします。何人いますか？
2. そのうちどれが全射的ですか?そのうちのどれかが単射的ですか？
3. $B$ から $A$ までの関数はいくつありますか?そのうち何人が注射的ですか?
4. $\{1, 2, 3, 4\}$ からそれ自体までの全単射は何個ありますか?
:::

::: exercise exr:fun-image-intersection {level=2}
$f \colon A \to B$ とし、$S$ と $S'$ を $A$ のサブセットとします。

1. $f(S \cup S') = f(S) \cup f(S')$ を証明してください。
2. $f(S \cap S') \subseteq f(S) \cap f(S')$ を証明してください。
3. $f$ が単射である場合に限り、$A$ のすべてのサブセット $S$ および $S'$ について $f(S \cap S') = f(S) \cap f(S')$ であることを証明します。
:::

::: exercise exr:fun-preimage-operations {level=2}
$f \colon A \to B$ とし、$(T_i)_{i \in I}$ を $B$ のサブセットのファミリーとします。それを証明してください
$$ f^{-1}\Bigl(\bigcup_{i \in I} T_i\Bigr) = \bigcup_{i \in I} f^{-1}(T_i), \qquad f^{-1}\Bigl(\bigcap_{i \in I} T_i\Bigr) = \bigcap_{i \in I} f^{-1}(T_i) $$
および $B$ のサブセット $T$ および $U$ の $f^{-1}(T \setminus U) = f^{-1}(T) \setminus f^{-1}(U)$。次に、$f(S \setminus S') = f(S) \setminus f(S')$ が失敗する可能性があることを例で示します。
:::

::: exercise exr:fun-prove-bijective {level=2}
$A = \mathbb{R} \setminus \{1\}$ と $f \colon A \to A$、$f(x) = \tfrac{x + 1}{x - 1}$ とします。

1. 各 $x \in A$ の $f(x) \neq 1$ を確認し、$f$ が $A$ から $A$ までの関数であることを確認します。
2. $f(f(x))$ を計算します。
3. $f$ は全単射であると結論付け、$f^{-1}$ を見つけます。
:::

::: exercise exr:fun-image-preimage-equal {level=2}
$f \colon A \to B$ にしましょう。

1. $f$ が全射である場合に限り、各 $T \subseteq B$ について $f(f^{-1}(T)) = T$ であることを証明します。
2. $f$ が単射である場合に限り、各 $S \subseteq A$ について $f^{-1}(f(S)) = S$ であることを証明します。
:::

::: exercise exr:fun-lean-surjective-comp {level=2 lean=true}
Lean with Mathlib では、`Function.Surjective f` は `∀ b, ∃ a, f a = b` を意味します。 @prop:comp-surjective の証明を完了してください。

```lean
example {α β γ : Type} (f : α → β) (g : β → γ)
    (hf : Function.Surjective f) (hg : Function.Surjective g) :
    Function.Surjective (g ∘ f) := by
  intro c
  obtain ⟨b, hb⟩ := hg c
  sorry
```

戦術 `obtain ⟨b, hb⟩ := hg c` は、要素 $b$ と `hg` が `c` に与える $g(b) = c$ を取得し、方程式に `hb` という名前を付けます。 `sorry` をさらに 2 行で置き換えます。もう 1 つの `obtain` と、要素と証明のペアを含む `exact` です。あなたの証明を本文の証明と比較してください。
:::

::: exercise exr:fun-right-inverse-choice {level=3}
$f \colon A \to B$ を全射的とします。

1. ファミリ $(f^{-1}(\{b\}))_{b \in B}$ に選択した公理を使用して、$f$ の右逆 $h$ を構築します。
2. $f$ の各右逆行列が単射であることを証明します。
3. $f(1) = f(2) = a$ と $f(3) = f(4) = b$ を使用して、$f \colon \{1, 2, 3, 4\} \to \{a, b\}$ の正しい逆行列をすべて見つけます。
4. $f \colon \mathbb{R} \to [0, \infty)$、$f(x) = x^2$ に、選択公理なしで書き留めることができる正しい逆行列がある理由を説明してください。
:::

::: exercise exr:fun-comp-injective-converse {level=3}
$f \colon A \to B$ と $g \colon B \to C$ とします。

1. $g \circ f$ が単射であれば、$f$ も単射であることを証明します。
2. $g \circ f$ が全射的であれば、$g$ も全射的であることを証明します。
3. $g \circ f$ 全単射で $f$ と $g$ を見つけますが、$f$ は全単射ではなく、$g$ は単射ではありません。
4. $g \circ f$ が単射的であり、$f$ が全射的である場合、$g$ は単射的であることを証明します。
:::

::: exercise exr:fun-cancel {level=3}
$f \colon A \to B$ にしましょう。

1. すべての集合 $X$ およびすべての関数 $u, v \colon X \to A$ について、方程式 $f \circ u = f \circ v$ が $u = v$ を暗黙的に示す場合に限り、$f$ が単射であることを証明します。
2. すべての集合 $Y$ およびすべての関数 $u, v \colon B \to Y$ について、方程式 $u \circ f = v \circ f$ が $u = v$ を暗黙的に示す場合に限り、$f$ が全射であることを証明します。
:::

::: exercise exr:fun-finite-inj-surj {level=3}
$A$ を有限集合とし、$f \colon A \to A$ とします。

1. $f$ が全射である場合に限り、$f$ が単射であることを証明します。サイズは$A$、$f(A)$をご使用ください。
2. $A = \mathbb{N}$ では両方向が失敗することを示します。$\mathbb{N}$ から $\mathbb{N}$ への全射ではない単射関数と、単射ではない全射関数を見つけます。
3. $f \colon A \to A$ を単射とし、$A$ を有限とします。 $f$ の $k \geq 1$ コピーの複合 $f \circ f \circ \cdots \circ f$ が $\operatorname{id}_A$ であることを証明します。 ($A$ の全単射のリスト $\operatorname{id}_A, f, f \circ f, \dots$ を見てください。その数は有限です。)
:::

::: exercise exr:fun-lean-left-inverse {level=3 lean=true}
Lean with Mathlib では、`Function.LeftInverse g f` は `∀ x, g (f x) = x` を意味します。 @prop:left-inverse-injective のパート 1 を証明します。

```lean
example {α β : Type} (f : α → β) (g : β → α)
    (h : Function.LeftInverse g f) : Function.Injective f := by
  sorry
```

@sec:functions-in-lean のように、`intro a b hab` から始めます。次に、目標 `a = b` を 2 つの方程式 `h a` と `h b` で右から左に読み書きします。結果を 1 行で与える Mathlib の補題を見つけます。
:::

::: exercise exr:fun-imo-1987 {level=4 source=djukic2006}
各 $n \in \mathbb{N}$ に対して $f(f(n)) = n + 1987$ を持つ関数 $f \colon \mathbb{N} \to \mathbb{N}$ が存在しないことを証明します。これは 1987 年の国際数学オリンピック [@djukic2006] の問題 4 でした。

1. 各 $n$ について $f(n + 1987) = f(n) + 1987$ であることを証明します。 ($f(f(f(n)))$ を 2 つの方法で計算します。)
2. 1987 で割った $f(n)$ の余りは $n$ の余りにのみ依存するため、$f$ は $\{0, 1, \dots, 1986\}$ からそれ自体に関数 $r$ を与えると結論付けます。
3. $r \circ r$ が恒等式であり、$r$ が固定点、つまり $r(k) = k$ を持つ $k$ を持っていることを証明します。
4. 不動点から矛盾を導出する。
5. どの数値 $m \geq 1$ に対して、各 $n$ に対して $f(f(n)) = n + m$ を含む関数 $f \colon \mathbb{N} \to \mathbb{N}$ がありますか?
:::

## それについて話してください

- 「関数 $x^2$」がこの章の意味ではまだ関数ではない理由を友人に説明してください。どの 2 つのセットに名前を付ける必要がありますか?「それは単射的ですか?」に対する答えはどのようになりますか?そして「それは全主観的ですか？」彼らと一緒に変わりますか？
- 都市とその人々の電話番号: 「個人から電話番号へ」は機能ですか? 「相手に電話番号を伝える」機能はありますか？それぞれの方向で何が問題になるのか、そして 2 つのセット間の全単射が何を意味するのかについて話し合います。
- なぜ作文は右から左に読むのでしょうか? 「最初に $f$、次に $g$」を表す $f ; g$ のような表記がよいかどうかパートナーと話し合い、日常生活の中で 2 つのステップの順序が重要となる箇所を見つけてください。
